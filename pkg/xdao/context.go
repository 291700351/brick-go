package xdao

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"gorm.io/gorm"

	"github.com/291700351/brick-go/pkg/xerr"
)

// defaultDB 是进程内的默认连接池。Init / MustNew / SetDefault 都会登记它，
// brick gen 生成的 dao.From(ctx) 与 RunTx 从这里取连接——ServiceContext 里
// 不再持有 *gorm.DB，repo 只吃 ctx。
//
// 单库单服务是常态；多库或测试里要换库，用 SetDefault 显式指定。
var defaultDB atomic.Pointer[gorm.DB]

// Init 只登记配置、不建连接。模板在 NewServiceContext 里调它，
// 于是"只转发 rpc、压根不碰库"的服务不配 Dsn 也能起来，
// 第一次真正取连接（DAO/Transaction/DB）时才连库。
var (
	initCfg  Config
	initSet  atomic.Bool
	initOnce sync.Once
	initErr  error
)

// Init 登记懒连接配置，进程内可重复调用，以最后一次为准（已建立的连接不会重建）。
func Init(cfg Config) {
	initCfg = cfg
	initSet.Store(true)
}

// lazyDB 首次取连接时才真正连库；配置为空说明这个服务不用库，返回 nil。
func lazyDB() *gorm.DB {
	if db := defaultDB.Load(); db != nil {
		return db
	}
	if !initSet.Load() {
		return nil
	}
	initOnce.Do(func() {
		db, err := New(initCfg)
		if err != nil {
			initErr = err
			return
		}
		defaultDB.Store(db)
	})
	if initErr != nil {
		panic(fmt.Errorf("xdao: 懒连接失败（检查 DB.Dsn）: %w", initErr))
	}
	return defaultDB.Load()
}

// SetDefault 注册进程默认连接池。多次调用以最后一次为准。
func SetDefault(db *gorm.DB) {
	defaultDB.Store(db)
}

// Default 返回默认连接池：显式 SetDefault 过的优先，其次是 Init 登记的懒连接配置。
// 都没有（纯转发服务）时返回 nil。
func Default() *gorm.DB {
	return lazyDB()
}

// txKey 是 ctx 里存事务句柄的私有 key，外面拿不到，不会和别的包撞。
type txKey struct{}

// WithTx 把事务句柄绑进 ctx。生成的 Transaction 用它，业务代码不要直接调。
func WithTx(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

// TxFrom 取 ctx 绑定的事务；不在事务里返回 false。
func TxFrom(ctx context.Context) (*gorm.DB, bool) {
	if ctx == nil {
		return nil, false
	}
	tx, ok := ctx.Value(txKey{}).(*gorm.DB)
	return tx, ok && tx != nil
}

// DBFrom 事务优先，否则用 fallback（调用方自己的连接，比如多库场景）。
func DBFrom(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if tx, ok := TxFrom(ctx); ok {
		return tx
	}
	return fallback
}

// DB 事务优先，否则用默认连接池。
func DB(ctx context.Context) *gorm.DB {
	return DBFrom(ctx, Default())
}

// RunTx 是业务唯一需要的事务入口：已经在事务里就复用外层（不嵌套 savepoint），
// 否则用当前连接起一个事务，并把事务句柄绑进回调的 ctx。
//
// 回调里用 repo.NewXxxRepo(ctx) 构造出来的 repo 自动落到这个事务上：
//
//	err := xdao.RunTx(ctx, func(ctx context.Context) error {
//		r := repo.NewOrderRepo(ctx)
//		if err := r.Create(&order); err != nil {
//			return err
//		}
//		_, err := r.UpdatesById(order.Id, map[string]any{"status": 2})
//		return err
//	})
//
// 回调返回 error 时回滚；panic 也会回滚（gorm Transaction 内置 recover 后重抛）。
func RunTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := TxFrom(ctx); ok {
		return fn(ctx)
	}
	db := DB(ctx)
	if db == nil {
		return xerr.New(xerr.CodeInternal, "数据库未初始化：先 xdao.Init(cfg) 或用 xdao.SetDefault(db)")
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(WithTx(ctx, tx))
	})
}
