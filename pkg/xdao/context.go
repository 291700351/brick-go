package xdao

import (
	"context"
	"sync/atomic"

	"gorm.io/gorm"
)

// defaultDB 是进程内的默认连接池。MustNew 会注册它，brick gen 生成的
// svc.DAO / svc.Transaction 从它取连接，这样"模板铺的 svc"和"gen 生成的 svc"
// 之间不需要字段契约，老项目跑一次 gen 就能编译。
//
// 单库单服务是常态；多库或测试里要换库，用 SetDefault 显式指定。
var defaultDB atomic.Pointer[gorm.DB]

// SetDefault 注册进程默认连接池。多次调用以最后一次为准。
func SetDefault(db *gorm.DB) {
	defaultDB.Store(db)
}

// Default 返回默认连接池；没注册过时是 nil。
func Default() *gorm.DB {
	return defaultDB.Load()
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

// DBFrom 事务优先，否则用 fallback（通常是 ServiceContext.DB）。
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
