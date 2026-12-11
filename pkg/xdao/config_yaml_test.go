package xdao

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

// Config 的 yaml 标签要和字段一一对上：直接 yaml.Unmarshal 到 Config 就能用，
// 不必在每个项目里再抄一份 DB struct。
func TestConfigYamlTags(t *testing.T) {
	const src = `
driver: sqlite
dsn: ":memory:"
max_open_conns: 50
max_idle_conns: 10
conn_max_lifetime: 30m
conn_max_idle_time: 5m
log_level: warn
slow_threshold: 300ms
ignore_not_found_error: true
table_prefix: app_
disable_prepare_stmt: true
op_log: true
`
	var c Config
	if err := yaml.Unmarshal([]byte(src), &c); err != nil {
		t.Fatalf("yaml 解析失败: %v", err)
	}

	if c.Driver != "sqlite" || c.Dsn != ":memory:" {
		t.Fatalf("driver/dsn 没解析: %+v", c)
	}
	if c.MaxOpenConns != 50 || c.MaxIdleConns != 10 {
		t.Fatalf("连接池大小没解析: %+v", c)
	}
	if c.ConnMaxLifetime != 30*time.Minute || c.ConnMaxIdleTime != 5*time.Minute {
		t.Fatalf("连接生命周期没解析: %+v", c)
	}
	if c.LogLevel != "warn" || c.SlowThreshold != 300*time.Millisecond {
		t.Fatalf("日志配置没解析: %+v", c)
	}
	if !c.IgnoreNotFoundError || !c.DisablePrepareStmt || !c.OpLog {
		t.Fatalf("布尔开关没解析: %+v", c)
	}
	if c.TablePrefix != "app_" {
		t.Fatalf("表前缀没解析: %+v", c)
	}
}

// 解析出来的配置要能直接用：sqlite 内存库能开连接、能查。
func TestConfigYamlThenOpen(t *testing.T) {
	const src = `
driver: sqlite
dsn: ":memory:"
log_level: error
`
	var c Config
	if err := yaml.Unmarshal([]byte(src), &c); err != nil {
		t.Fatalf("yaml 解析失败: %v", err)
	}

	db, err := New(c)
	if err != nil {
		t.Fatalf("按 yaml 配置建连接失败: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("取底层连接失败: %v", err)
	}
	defer func(sqlDB *sql.DB) {
		err := sqlDB.Close()
		if err != nil {
			fmt.Printf("database close error: %v\n", err)
		}
	}(sqlDB)

	var one int
	if err := db.Raw("select 1").Scan(&one).Error; err != nil || one != 1 {
		t.Fatalf("查询失败: one=%d err=%v", one, err)
	}
}
