package xdao

import (
	"testing"

	"gorm.io/gorm"
)

type snowUser struct {
	SnowflakeModel

	Name string `gorm:"size:32"`
}

func (*snowUser) TableName() string { return "snow_users" }

type autoUser struct {
	Model

	Name string `gorm:"size:32"`
}

func (*autoUser) TableName() string { return "auto_users" }

func openSnow(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := New(Config{Driver: "sqlite", Dsn: ":memory:", LogLevel: "silent"})
	if err != nil {
		t.Fatalf("sqlite 连接失败: %v", err)
	}
	t.Cleanup(func() { _ = Close(db) })
	if err := db.AutoMigrate(&snowUser{}, &autoUser{}); err != nil {
		t.Fatalf("AutoMigrate 失败: %v", err)
	}
	return db
}

// 内嵌 SnowflakeModel 的模型，Create 前必须把 Id 补上——以前标记方法用了值接收者，
// 补号是空操作，插入的主键全是 0，第二条就主键冲突。
func TestSnowflake_CreateAssignsID(t *testing.T) {
	db := openSnow(t)

	a := &snowUser{Name: "a"}
	if err := db.Create(a).Error; err != nil {
		t.Fatalf("插入失败: %v", err)
	}
	b := &snowUser{Name: "b"}
	if err := db.Create(b).Error; err != nil {
		t.Fatalf("第二条插入失败: %v", err)
	}

	if a.Id == 0 || b.Id == 0 {
		t.Fatalf("主键没补上: a=%d b=%d", a.Id, b.Id)
	}
	if a.Id == b.Id {
		t.Fatalf("两条记录主键重复: %d", a.Id)
	}

	var got snowUser
	if err := db.First(&got, a.Id).Error; err != nil {
		t.Fatalf("按 Id 回查失败: %v", err)
	}
	if got.Name != "a" {
		t.Fatalf("回查内容不对: %+v", got)
	}
}

// 批量插入：切片里的每个元素都要补号。
func TestSnowflake_CreateInBatches(t *testing.T) {
	db := openSnow(t)

	list := []*snowUser{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	if err := db.CreateInBatches(list, 2).Error; err != nil {
		t.Fatalf("批量插入失败: %v", err)
	}

	seen := make(map[int64]bool, len(list))
	for _, item := range list {
		if item.Id == 0 {
			t.Fatalf("批量插入没补号: %+v", item)
		}
		if seen[item.Id] {
			t.Fatalf("批量插入主键重复: %d", item.Id)
		}
		seen[item.Id] = true
	}
}

// 调用方自己指定了主键（比如从上游同步数据）就不要覆盖。
func TestSnowflake_KeepExplicitID(t *testing.T) {
	db := openSnow(t)

	u := &snowUser{Name: "x"}
	u.Id = 123456789
	if err := db.Create(u).Error; err != nil {
		t.Fatalf("插入失败: %v", err)
	}
	if u.Id != 123456789 {
		t.Fatalf("显式主键被覆盖: %d", u.Id)
	}
}

// 普通自增主键的模型不受影响：补号只认 SnowflakeModel。
func TestSnowflake_AutoIncrementUntouched(t *testing.T) {
	db := openSnow(t)

	a := &autoUser{Name: "a"}
	if err := db.Create(a).Error; err != nil {
		t.Fatalf("插入失败: %v", err)
	}
	if a.Id != 1 {
		t.Fatalf("自增主键被改写: %d", a.Id)
	}
}
