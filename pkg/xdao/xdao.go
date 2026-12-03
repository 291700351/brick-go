// Package xdao GORM 接入层：连接、连接池、日志、基础模型、分页、事务、仓储基类。
//
// 目标是把「一张表一套 repo」的样板代码收敛到一处，
// 业务 repo 只写具体查询，不重复配置连接池和 Logger。
package xdao

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// Config 连接配置。
//
// Driver 决定用哪种数据库：mysql（默认）/ postgres / sqlite / sqlserver，
// 其它方言用 RegisterDriver 注册后在这里写驱动名。换库只改 Driver + Dsn，
// 连接池、日志、事务、分页、错误翻译这些上层能力与数据库无关。
// 字段都带 yaml / json 标签，两种加载方式都能直接认：
//   - go-zero 的 conf（yaml → struct）：按字段名匹配，大小写不敏感（Dsn / dsn / DSN 都行）
//   - 直接 yaml.Unmarshal：按 yaml 标签匹配，用小写下划线（dsn / max_open_conns）
//
// 这样既能塞进 go-zero 的 Config，也能被普通 yaml 配置（viper、自研 loader）解析。
type Config struct {
	// Driver 数据库类型，空值按 mysql 处理（兼容只有 Dsn 的老配置）。
	Driver string `yaml:"driver" json:",omitempty"`

	// Dsn 连接串，格式随 Driver 变化：
	//   mysql     root:pass@tcp(127.0.0.1:3306)/app?charset=utf8mb4&parseTime=True&loc=Local
	//   postgres  host=127.0.0.1 user=postgres password=pass dbname=app port=5432 sslmode=disable
	//   sqlite    /var/data/app.db 或 :memory:（内存库，进程退出即丢）
	//   sqlserver sqlserver://sa:pass@127.0.0.1:1433?database=app
	Dsn string `yaml:"dsn" json:",omitempty"`

	MaxOpenConns    int           `yaml:"max_open_conns" json:",omitempty"`
	MaxIdleConns    int           `yaml:"max_idle_conns" json:",omitempty"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" json:",omitempty"`
	ConnMaxIdleTime time.Duration `yaml:"conn_max_idle_time" json:",omitempty"`

	// LogLevel silent / error / warn / info
	LogLevel            string        `yaml:"log_level" json:",omitempty"`
	SlowThreshold       time.Duration `yaml:"slow_threshold" json:",omitempty"`
	IgnoreNotFoundError bool          `yaml:"ignore_not_found_error" json:",omitempty"`

	TablePrefix        string `yaml:"table_prefix" json:",omitempty"`
	DisablePrepareStmt bool   `yaml:"disable_prepare_stmt" json:",omitempty"`

	// OpLog 逐条 SQL 打一行 op 日志（op/表/行数/耗时），默认关。
	// 排查慢接口时打开，比 GORM 的完整 SQL 日志轻。
	OpLog bool `yaml:"op_log" json:",omitempty"`
}

// New 建立连接并配置连接池。只应该调用一次，由 ServiceContext 持有。
func New(cfg Config) (*gorm.DB, error) {
	if strings.TrimSpace(cfg.Dsn) == "" {
		return nil, errors.New("xdao: dsn is empty")
	}

	dialector, err := openDialector(cfg)
	if err != nil {
		return nil, err
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		// 单条写操作不需要额外开事务，需要时用 xdao.Tx
		SkipDefaultTransaction:                   true,
		PrepareStmt:                              !cfg.DisablePrepareStmt,
		Logger:                                   NewLogger(cfg),
		DisableForeignKeyConstraintWhenMigrating: true,
		// 把 "Duplicate entry" 这类驱动错误翻译成 gorm.ErrDuplicatedKey
		TranslateError: true,
		NamingStrategy: schema.NamingStrategy{
			TablePrefix: cfg.TablePrefix,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("xdao: open %s: %w", normalizeDriver(cfg.Driver), err)
	}

	// 逐条 SQL 的轻量 op 日志，按配置打开
	SetOpLog(cfg.OpLog)

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("xdao: get sql.DB: %w", err)
	}

	maxOpen := withDefault(cfg.MaxOpenConns, 50)
	maxIdle := withDefault(cfg.MaxIdleConns, 10)
	if normalizeDriver(cfg.Driver) == "sqlite" {
		// sqlite 一把写锁：连接开多了只会互相等锁。
		// :memory: 更极端——每个连接一份独立数据，多连接直接"丢表"，所以强制单连接。
		if cfg.MaxOpenConns <= 0 {
			maxOpen = 1
		}
		if cfg.MaxIdleConns <= 0 {
			maxIdle = 1
		}
	}

	sqlDB.SetMaxOpenConns(maxOpen)
	sqlDB.SetMaxIdleConns(maxIdle)
	sqlDB.SetConnMaxLifetime(withDuration(cfg.ConnMaxLifetime, time.Hour))
	if cfg.ConnMaxIdleTime > 0 {
		sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	}

	return db, nil
}

// MustNew 启动阶段用，失败直接 panic，避免带着坏连接跑起来。
func MustNew(cfg Config) *gorm.DB {
	db, err := New(cfg)
	if err != nil {
		panic(err)
	}
	// 注册为进程默认连接池：brick gen 生成的 svc.DAO / Transaction 从这里取连接。
	SetDefault(db)
	Init(cfg)
	return db
}

// Close 优雅关闭。
func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Ping 启动时可选的连通性检查。
func Ping(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

func withDefault(value, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}

func withDuration(value, fallback time.Duration) time.Duration {
	if value <= 0 {
		return fallback
	}
	return value
}
