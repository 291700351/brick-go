// Code scaffolded by goctl. Safe to edit.
//
// 本模板已接入 brick：DB（可选）、事务、requestId 都在这里。
// internal/query、internal/dao 属于生成物（brick gen），需要时再在 logic 里 import，
// goctl 的 rpc 模板拿不到模块路径，不能替你写这条 import。

package svc

import (
	"context"

	{{.imports}}

	"github.com/291700351/brick-go/pkg/xdao"
	"github.com/291700351/brick-go/pkg/xerr"
	"gorm.io/gorm"
)

// ServiceContext 全局依赖容器：只放长生命周期的东西（配置、连接池）。
// 请求级的东西（事务）一律按 ctx 现取，不落到字段上。
type ServiceContext struct {
	Config config.Config

	// DB 连接池入口；Dsn 没配时为 nil。
	DB *gorm.DB
}

func NewServiceContext(c config.Config, db *gorm.DB) *ServiceContext {
	return &ServiceContext{
		Config: c,
		DB:     db,
	}
}

// DBFrom 当前 ctx 里的连接：在事务里就是事务句柄，否则是连接池。
// logic 里统一用它，别直接摸 s.DB，事务才不会漏。
func (s *ServiceContext) DBFrom(ctx context.Context) *gorm.DB {
	if tx, ok := txFrom(ctx); ok {
		return tx
	}
	return s.DB
}

// Transaction 事务入口：回调里的 ctx 已绑定事务，DBFrom(ctx) 自动落到同一事务。
// 已在事务中再次调用会复用外层，不会开嵌套 savepoint。
func (s *ServiceContext) Transaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if s.DB == nil {
		return xerr.New(xerr.CodeInternal, "未配置 DB，无法开启事务")
	}
	if _, ok := txFrom(ctx); ok {
		return fn(ctx)
	}
	return xdao.Tx(ctx, s.DB, func(tx *gorm.DB) error {
		return fn(withTx(ctx, tx))
	})
}

// txKey 是 ctx 里存事务句柄的私有 key，外面拿不到，不会和别的包撞。
type txKey struct{}

func withTx(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

func txFrom(ctx context.Context) (*gorm.DB, bool) {
	if ctx == nil {
		return nil, false
	}
	tx, ok := ctx.Value(txKey{}).(*gorm.DB)
	return tx, ok && tx != nil
}
