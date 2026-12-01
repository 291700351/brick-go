package xdao

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"gorm.io/gorm"
)

// DefaultName 默认连接池的名字。命名池里用这个名字等价于 SetDefault。
const DefaultName = "default"

// namedDB 进程内登记的第二、第三…套连接池：主库 + 报表库 + 冷库…
//
// 与 defaultDB 分开存，是为了保持老用法（SetDefault/Default/Init 懒连接）完全不变：
// 不登记命名池时，DB(ctx) 的行为和以前一模一样。
var namedDB sync.Map // map[string]*gorm.DB

type dbNameKey struct{}

// Register 登记一个命名连接池。name 为空或 "default" 时等价于 SetDefault。
// 重复登记以最后一次为准（和 SetDefault 一致），便于测试里换库。
func Register(name string, db *gorm.DB) {
	name = strings.TrimSpace(name)
	if name == "" || name == DefaultName {
		SetDefault(db)
		return
	}
	namedDB.Store(name, db)
}

// Unregister 移除命名连接池，主要给测试和热切换用；不存在时是空操作。
func Unregister(name string) {
	namedDB.Delete(strings.TrimSpace(name))
}

// Named 取命名连接池；第二个返回值为 false 表示没登记过。
func Named(name string) (*gorm.DB, bool) {
	value, ok := namedDB.Load(strings.TrimSpace(name))
	if !ok {
		return nil, false
	}
	return value.(*gorm.DB), true
}

// Names 返回已登记的命名池（不含 default），排序后便于排查。
func Names() []string {
	names := make([]string, 0, 8)
	namedDB.Range(func(key, _ any) bool {
		names = append(names, key.(string))
		return true
	})
	sort.Strings(names)
	return names
}

// WithDB 把"这次请求用哪个库"绑进 ctx。之后的 repo（dao.From(ctx)）自动跟随，
// 不用改生成物：它们取的就是 xdao.DB(ctx)。
//
//	ctx = xdao.WithDB(ctx, "report")
//	list, err := repo.NewOrderRepo(ctx).Query().Find()   // 打到 report 库
func WithDB(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, dbNameKey{}, strings.TrimSpace(name))
}

// DBName 取 ctx 上指定的库名；空字符串表示没指定（走默认池）。
func DBName(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	name, _ := ctx.Value(dbNameKey{}).(string)
	return name
}

// DBOf 显式指定库：事务优先（事务内不允许换库），否则按名字取，空名字取默认池。
// 名字不存在时返回错误，调用方可以优雅处理（RunTxOn 就走这条）。
func DBOf(ctx context.Context, name string) (*gorm.DB, error) {
	if tx, ok := TxFrom(ctx); ok {
		return tx, nil
	}
	name = strings.TrimSpace(name)
	if name == "" || name == DefaultName {
		db := Default()
		if db == nil {
			return nil, fmt.Errorf("xdao: 默认连接池未初始化：先 xdao.Init(cfg)、xdao.SetDefault(db) 或 xdao.MustNew(cfg)")
		}
		return db, nil
	}
	if db, ok := Named(name); ok {
		return db, nil
	}
	return nil, fmt.Errorf("xdao: 未注册的连接池 %q（已注册：%s）；用 xdao.Register(name, db) 登记", name, strings.Join(Names(), ", "))
}

// resolve 是 DB(ctx) 的内部解析：事务 > ctx 指定库 > 默认池。
// 名字写错属于配置问题，直接 panic（和懒连接失败一致），
// 需要拿到 error 的场景用 DBOf。
func resolve(ctx context.Context) *gorm.DB {
	if tx, ok := TxFrom(ctx); ok {
		return tx
	}
	name := DBName(ctx)
	if name == "" {
		return Default()
	}
	db, err := DBOf(ctx, name)
	if err != nil {
		panic(err)
	}
	return db
}
