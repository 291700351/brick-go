package xdao

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/291700351/brick-go/pkg/xerr"
)

type drvUser struct {
	SnowflakeModel

	Username string `gorm:"size:32;uniqueIndex:uk_drv_users_username"`
}

func (*drvUser) TableName() string { return "drv_users" }

func openSQLite(t *testing.T, driver string) *gorm.DB {
	t.Helper()
	db, err := New(Config{Driver: driver, Dsn: ":memory:", LogLevel: "silent"})
	if err != nil {
		t.Fatalf("sqlite 连接失败: %v", err)
	}
	t.Cleanup(func() { _ = Close(db) })
	if err := db.AutoMigrate(&drvUser{}); err != nil {
		t.Fatalf("AutoMigrate 失败: %v", err)
	}
	return db
}

func TestDrivers_Builtin(t *testing.T) {
	got := Drivers()
	set := make(map[string]bool, len(got))
	for _, name := range got {
		set[name] = true
	}
	for _, want := range []string{"mysql", "postgres", "sqlite", "sqlserver"} {
		if !set[want] {
			t.Fatalf("内置驱动缺少 %q，当前只有：%v", want, got)
		}
	}
}

func TestNew_UnsupportedDriver(t *testing.T) {
	_, err := New(Config{Driver: "oracle", Dsn: "whatever"})
	if err == nil {
		t.Fatal("未注册的驱动应该直接报错")
	}
	if !strings.Contains(err.Error(), "不支持的数据库驱动") {
		t.Fatalf("错误提示应给出已注册驱动，实际：%v", err)
	}
}

func TestNew_DriverAlias(t *testing.T) {
	// sqlite3 是常见别名，应等价于 sqlite
	db := openSQLite(t, "sqlite3")
	if err := Ping(db); err != nil {
		t.Fatalf("别名驱动 Ping 失败: %v", err)
	}
}

func TestRegisterDriver_Custom(t *testing.T) {
	RegisterDriver("memdb", func(cfg Config) (gorm.Dialector, error) {
		return sqlite.Open(cfg.Dsn), nil
	})

	db := openSQLite(t, "memdb")
	u := &drvUser{Username: "custom"}
	u.Id = 1
	if err := db.Create(u).Error; err != nil {
		t.Fatalf("自定义驱动建表写入失败: %v", err)
	}

	var count int64
	if err := db.Model(&drvUser{}).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("自定义驱动查询异常: count=%d err=%v", count, err)
	}
}

func TestSQLite_DuplicateKeyTranslated(t *testing.T) {
	db := openSQLite(t, "sqlite")

	first := &drvUser{Username: "dup"}
	first.Id = 1
	if err := db.Create(first).Error; err != nil {
		t.Fatalf("首次插入失败: %v", err)
	}

	second := &drvUser{Username: "dup"}
	second.Id = 2
	err := db.Create(second).Error
	if err == nil {
		t.Fatal("唯一键冲突应该报错")
	}

	// 换库后错误翻译仍然生效：靠 gorm 的 TranslateError + 统一 sentinel
	translated := TranslateGormErr(err)
	if !errors.Is(translated, xerr.ErrConflict) {
		t.Fatalf("唯一键冲突应翻译成 xerr.ErrConflict，实际：%v", translated)
	}
}

func TestSQLite_RunTxRollback(t *testing.T) {
	db := openSQLite(t, "sqlite")
	SetDefault(db)
	t.Cleanup(func() { SetDefault(nil) })

	err := RunTx(context.Background(), func(ctx context.Context) error {
		u := &drvUser{Username: "rollback"}
		u.Id = 10
		if err := DB(ctx).Create(u).Error; err != nil {
			return err
		}
		return errors.New("boom")
	})
	if err == nil {
		t.Fatal("回调返回错误时事务应回滚")
	}

	var count int64
	if err := db.Model(&drvUser{}).Where("username = ?", "rollback").Count(&count).Error; err != nil {
		t.Fatalf("回滚后查询失败: %v", err)
	}
	if count != 0 {
		t.Fatalf("事务应已回滚，实际残留 %d 行", count)
	}
}
