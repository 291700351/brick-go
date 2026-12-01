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

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// Config 连接配置。Dsn 为空时用下面的字段拼装。
type Config struct {
	Dsn string

	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration

	// LogLevel silent / error / warn / info
	LogLevel            string
	SlowThreshold       time.Duration
	IgnoreNotFoundError bool

	TablePrefix        string
	DisablePrepareStmt bool

	// OpLog 逐条 SQL 打一行 op 日志（op/表/行数/耗时），默认关。
	// 排查慢接口时打开，比 GORM 的完整 SQL 日志轻。
	OpLog bool
}

// New 建立连接并配置连接池。只应该调用一次，由 ServiceContext 持有。
func New(cfg Config) (*gorm.DB, error) {
	if strings.TrimSpace(cfg.Dsn) == "" {
		return nil, errors.New("xdao: dsn is empty")
	}

	db, err := gorm.Open(mysql.Open(cfg.Dsn), &gorm.Config{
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
		return nil, fmt.Errorf("xdao: open mysql: %w", err)
	}

	// 逐条 SQL 的轻量 op 日志，按配置打开
	SetOpLog(cfg.OpLog)

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("xdao: get sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(withDefault(cfg.MaxOpenConns, 50))
	sqlDB.SetMaxIdleConns(withDefault(cfg.MaxIdleConns, 10))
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
