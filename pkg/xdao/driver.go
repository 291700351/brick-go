package xdao

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"gorm.io/gorm"
)

// DefaultDriver 不填 Config.Driver 时使用的数据库类型。
// 保持 mysql 是为了让老配置（只有 Dsn）继续可用，不用改一行就能升级。
const DefaultDriver = "mysql"

// DialectorFactory 按配置造出 gorm Dialector。
// 内置了 mysql / postgres / sqlite / sqlserver，其它方言用 RegisterDriver 注册。
type DialectorFactory func(cfg Config) (gorm.Dialector, error)

// driverRegistry 驱动名 -> 工厂。用 sync.Map 是为了让 RegisterDriver 能在
// 任意位置调用（包括业务 init），不与 New 抢锁。
var driverRegistry sync.Map

// RegisterDriver 注册（或覆盖）一个数据库驱动。
//
// 框架内置 mysql / postgres / sqlite / sqlserver；接 TiDB、OceanBase 这类
// 兼容 MySQL 协议但需要特殊 DSN 的库，用同一个 dialector 换个名字即可：
//
//	xdao.RegisterDriver("tidb", func(cfg xdao.Config) (gorm.Dialector, error) {
//		return mysql.Open(cfg.Dsn), nil
//	})
//	xdao.New(xdao.Config{Driver: "tidb", Dsn: "..."})
func RegisterDriver(name string, factory DialectorFactory) {
	name = normalizeDriver(name)
	if name == "" || factory == nil {
		return
	}
	driverRegistry.Store(name, factory)
}

// Drivers 返回已注册的驱动名（排序后），报错提示和 doctor 类工具用。
func Drivers() []string {
	names := make([]string, 0, 8)
	driverRegistry.Range(func(key, _ any) bool {
		names = append(names, key.(string))
		return true
	})
	sort.Strings(names)
	return names
}

func openDialector(cfg Config) (gorm.Dialector, error) {
	name := normalizeDriver(cfg.Driver)
	value, ok := driverRegistry.Load(name)
	if !ok {
		return nil, fmt.Errorf(
			"xdao: 不支持的数据库驱动 %q（已注册：%s）；自定义方言用 xdao.RegisterDriver 注册",
			name, strings.Join(Drivers(), ", "),
		)
	}
	return value.(DialectorFactory)(cfg)
}

// normalizeDriver 统一驱动名写法：大小写、空白、常见别名。
func normalizeDriver(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return DefaultDriver
	}
	// mariadb / mysql2 之类直接按 mysql 处理：协议和驱动完全兼容
	switch name {
	case "mariadb", "mysql2", "tidb":
		return "mysql"
	case "pg", "postgresql", "pgsql":
		return "postgres"
	case "sqlite3":
		return "sqlite"
	case "mssql", "sqlserver2019":
		return "sqlserver"
	}
	return name
}
