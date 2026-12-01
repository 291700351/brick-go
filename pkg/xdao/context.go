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

// DBFrom 事务优先，否则用 fallback（调用方自己持有的连接，显式传进来的优先于 ctx 上的库名）。
func DBFrom(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if tx, ok := TxFrom(ctx); ok {
		return tx
	}
	return fallback
}

// DB 解析顺序：事务 > ctx 上 WithDB 指定的命名池 > 默认池。
// 不指定库时行为和以前完全一致；指定了但没登记会 panic（配置问题，别静默落到默认库）。
func DB(ctx context.Context) *gorm.DB {
	if tx, ok := TxFrom(ctx); ok {
		return tx
	}
	if name := DBName(ctx); name != "" {
		db, err := DBOf(ctx, name)
		if err != nil {
			panic(err)
		}
		return db
	}
	return Default()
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
//
// 事务落在哪个库由 ctx 决定：WithDB(ctx, "report") 就在 report 库开事务，
// 没指定就用默认库。跨库写不在一个事务里——一个事务只属于一个连接池。
func RunTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return RunTxOn(ctx, DBName(ctx), fn)
}

// RunTxOn 在指定库上开事务（name 为空等于默认库）。
// 已经在事务里时直接复用外层，不会换库、也不嵌套 savepoint。
func RunTxOn(ctx context.Context, name string, fn func(ctx context.Context) error) error {
	if _, ok := TxFrom(ctx); ok {
		return fn(ctx)
	}
	db, err := DBOf(ctx, name)
	if err != nil {
		return xerr.WithCause(xerr.ErrInternal, err)
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(WithTx(ctx, tx))
	})
}
