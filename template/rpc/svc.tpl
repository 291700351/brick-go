// Code scaffolded by goctl. Safe to edit.
//
// 本模板已接入 brick：DB（可选）、requestId 在这里；
// DAO / Transaction 由 brick gen 生成（internal/svc/dao_gen.go），本文件不再写它们。
// internal/query、internal/dao 属于生成物，需要时再在 logic 里 import，
// goctl 的 rpc 模板拿不到模块路径，不能替你写这条 import。

package svc

import (
	"context"

	{{.imports}}

	"github.com/291700351/brick-go/pkg/xdao"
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
	// 有了 DB 就注册为进程默认，gen 生成的 DAO / Transaction 才能直接取到。
	if db != nil {
		xdao.SetDefault(db)
	}
	return &ServiceContext{
		Config: c,
		DB:     db,
	}
}

// DBFrom 当前 ctx 里的连接：在事务里就是事务句柄，否则是连接池。
// logic 里统一用它，别直接摸 s.DB，事务才不会漏。
func (s *ServiceContext) DBFrom(ctx context.Context) *gorm.DB {
	return xdao.DBFrom(ctx, s.DB)
}
