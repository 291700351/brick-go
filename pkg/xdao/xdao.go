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
//
// 三套标签各司其职，同一个结构体能被 go-zero 的 conf、普通 yaml、json 直接用：
//   - json：go-zero 的 conf 读它（`default=` 是 go-zero 的默认值语法），键名留空按字段名匹配，大小写不敏感
//   - yaml：直接 yaml.Unmarshal 时用 snake_case（dsn / max_open_conns / conn_max_lifetime）
//   - time.Duration 字段在 yaml 里必须带单位：1h / 30m / 200ms（写 3600 会报 expect string）
//
// 用法一：Config 里嵌它
//
//	type Config struct {
//		rest.RestConf
//		DB xdao.Config
//	}
//
// 用法二：不用 go-zero 的 project 里直接读 yaml
//
//	var cfg struct{ DB xdao.Config }
//	yaml.Unmarshal(data, &cfg)
type Config struct {
	// Driver 数据库类型，空值按 mysql 处理（兼容只有 Dsn 的老配置）。
	Driver string `json:",default=mysql" yaml:"driver"`

	// Dsn 连接串，格式随 Driver 变化：
	//   mysql     root:pass@tcp(127.0.0.1:3306)/app?charset=utf8mb4&parseTime=True&loc=Local
	//   postgres :  host=127.0.0.1 user=postgres password=pass dbname=app port=5432 sslmode=disable
	//   SQLite    /var/data/app.db 或 :memory:（内存库，进程退出即丢）
	//   SQLserver: sqlserver://sa:pass@127.0.0.1:1433?database=app
	Dsn string `json:",optional" yaml:"dsn"`

	MaxOpenConns    int           `json:",default=100" yaml:"max_open_conns"`
	MaxIdleConns    int           `json:",default=20" yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration `json:",default=1h" yaml:"conn_max_lifetime"`
	ConnMaxIdleTime time.Duration `json:",optional" yaml:"conn_max_idle_time"`

	// LogLevel silent / error / warn / info / debug。debug 会顺带打开逐条 op 日志。
	LogLevel            string        `json:",default=info" yaml:"log_level"`
	SlowThreshold       time.Duration `json:",default=200ms" yaml:"slow_threshold"`
	IgnoreNotFoundError bool          `json:",default=false" yaml:"ignore_not_found_error"`

	TablePrefix        string `json:",optional" yaml:"table_prefix"`
	DisablePrepareStmt bool   `json:",default=false" yaml:"disable_prepare_stmt"`

	// OpLog 逐条 SQL 打一行 op 日志（op/表/行数/耗时），默认关；
	// LogLevel=debug 时自动打开，不用两处都配。排查慢接口时比 GORM 的完整 SQL 日志轻。
	OpLog bool `json:",default=false" yaml:"op_log"`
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

	// 雪花主键补号（内嵌 SnowflakeModel 的模型）
	if err := registerSnowflakeCallback(db); err != nil {
		return nil, fmt.Errorf("xdao: register snowflake callback: %w", err)
	}

	// 逐条 SQL 的轻量 op 日志：显式打开，或 LogLevel=debug 时自动打开
	SetOpLog(cfg.OpLog || strings.EqualFold(cfg.LogLevel, "debug"))

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("xdao: get sql.DB: %w", err)
	}

	// 与 Config 的 json 默认值（100/20）保持一致：不填就按 100/20，别让"代码里不填"
	// 和"yaml 里不写"给出两套连接数。
	maxOpen := withDefault(cfg.MaxOpenConns, 100)
	maxIdle := withDefault(cfg.MaxIdleConns, 20)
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
