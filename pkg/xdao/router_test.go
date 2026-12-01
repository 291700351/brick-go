package xdao

import (
	"context"
	"strings"
	"testing"

	"gorm.io/gorm"
)

// 两块独立的内存库，模拟"主库 + 报表库"
func twoPools(t *testing.T) (main, report *gorm.DB) {
	t.Helper()
	main = openSQLite(t, "sqlite")
	report = openSQLite(t, "sqlite")
	SetDefault(main)
	Register("report", report)
	Register("cold", openSQLite(t, "sqlite"))
	t.Cleanup(func() {
		Unregister("report")
		Unregister("cold")
		SetDefault(nil)
	})
	return main, report
}

func countRows(t *testing.T, db *gorm.DB, username string) int64 {
	t.Helper()
	var n int64
	if err := db.Model(&drvUser{}).Where("username = ?", username).Count(&n).Error; err != nil {
		t.Fatalf("统计失败: %v", err)
	}
	return n
}

func TestRegister_NamedPools(t *testing.T) {
	db := openSQLite(t, "sqlite")
	Register("report", db)
	t.Cleanup(func() { Unregister("report") })

	if got, ok := Named("report"); !ok || got != db {
		t.Fatalf("Named 没取回登记的连接池")
	}

	names := Names()
	if len(names) == 0 || names[0] != "report" {
		t.Fatalf("Names 应包含 report，实际：%v", names)
	}

	// 空名字 / default 等价于 SetDefault，保持老用法
	Register("", db)
	t.Cleanup(func() { SetDefault(nil) })
	if Default() != db {
		t.Fatalf("Register(\"\") 应等价于 SetDefault")
	}
}

func TestWithDB_RoutesToNamedPool(t *testing.T) {
	main, report := twoPools(t)

	// 同一份写库代码，靠 ctx 决定落到哪个库
	create := func(ctx context.Context, id int64, username string) error {
		u := &drvUser{Username: username}
		u.Id = id
		return DB(ctx).Create(u).Error
	}

	if err := create(context.Background(), 1, "on-main"); err != nil {
		t.Fatalf("写主库失败: %v", err)
	}
	if err := create(WithDB(context.Background(), "report"), 2, "on-report"); err != nil {
		t.Fatalf("写报表库失败: %v", err)
	}

	if n := countRows(t, main, "on-main"); n != 1 {
		t.Fatalf("主库应有 1 行 on-main，实际 %d", n)
	}
	if n := countRows(t, report, "on-report"); n != 1 {
		t.Fatalf("报表库应有 1 行 on-report，实际 %d", n)
	}
	// 两个库互不可见，证明真的路由过去了，而不是写到同一个池
	if n := countRows(t, main, "on-report"); n != 0 {
		t.Fatalf("on-report 不应出现在主库")
	}
	if n := countRows(t, report, "on-main"); n != 0 {
		t.Fatalf("on-main 不应出现在报表库")
	}
}

func TestTxBeatsWithDB(t *testing.T) {
	twoPools(t)

	tx := &gorm.DB{}
	ctx := WithTx(WithDB(context.Background(), "report"), tx)
	if DB(ctx) != tx {
		t.Fatalf("事务内应无条件走事务，不能再看 ctx 上的库名")
	}
}

func TestDBName(t *testing.T) {
	if DBName(context.Background()) != "" {
		t.Fatalf("没指定时 DBName 应为空")
	}
	if got := DBName(WithDB(context.Background(), " report ")); got != "report" {
		t.Fatalf("库名应去空格，实际 %q", got)
	}
}

func TestRunTxOn_Rollback(t *testing.T) {
	main, report := twoPools(t)

	err := RunTxOn(context.Background(), "report", func(ctx context.Context) error {
		u := &drvUser{Username: "rollback-on-report"}
		u.Id = 3
		if err := DB(ctx).Create(u).Error; err != nil {
			return err
		}
		return context.Canceled
	})
	if err == nil {
		t.Fatal("回调返回错误应回滚")
	}
	if n := countRows(t, report, "rollback-on-report"); n != 0 {
		t.Fatalf("报表库应已回滚，实际残留 %d 行", n)
	}
	if n := countRows(t, main, "rollback-on-report"); n != 0 {
		t.Fatalf("主库不该有这条数据")
	}
}

func TestRunTxOn_UnknownPool(t *testing.T) {
	twoPools(t)

	err := RunTxOn(context.Background(), "nope", func(context.Context) error { return nil })
	if err == nil {
		t.Fatal("未注册的连接池应直接报错")
	}
	if !strings.Contains(err.Error(), "未注册的连接池") {
		t.Fatalf("错误提示不对：%v", err)
	}
}

func TestDB_UnknownPoolPanics(t *testing.T) {
	twoPools(t)

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("DB(ctx) 遇到未注册的库名应 panic，而不是静默用默认库")
		}
	}()
	DB(WithDB(context.Background(), "nope"))
}

func TestRunTx_UsesCtxPool(t *testing.T) {
	main, report := twoPools(t)

	ctx := WithDB(context.Background(), "report")
	err := RunTx(ctx, func(inner context.Context) error {
		u := &drvUser{Username: "tx-on-report"}
		u.Id = 4
		return DB(inner).Create(u).Error
	})
	if err != nil {
		t.Fatalf("在报表库开事务失败: %v", err)
	}
	if n := countRows(t, report, "tx-on-report"); n != 1 {
		t.Fatalf("数据应落在报表库，实际 %d", n)
	}
	if n := countRows(t, main, "tx-on-report"); n != 0 {
		t.Fatalf("数据不应落在主库")
	}
}
