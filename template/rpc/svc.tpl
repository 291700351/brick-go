// Code scaffolded by goctl. Safe to edit.
//
// 本模板已接入 brick：requestId 在 main 里；
// DB 由 xdao.Init 登记成懒连接，DAO / repo 由 brick gen 生成在 internal/dao、internal/repo。
// internal/query、internal/dao 属于生成物，需要时再在 logic 里 import，
// goctl 的 rpc 模板拿不到模块路径，不能替你写这条 import。

package svc

import (
	"context"

	{{.imports}}

	"github.com/291700351/brick-go/pkg/xdao"
	"gorm.io/gorm"
)

// ServiceContext 全局依赖容器：只放长生命周期的东西（配置）。
// 请求级的东西（连接、事务）一律按 ctx 现取，不落到字段上——字段缓存会串请求。
type ServiceContext struct {
	Config config.Config
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 连接池由 main 里的 xdao.Init 登记，是懒连接：不用库的服务启动时不会连库。
	return &ServiceContext{Config: c}
}

// DBFrom 当前 ctx 里的连接：在事务里就是事务句柄，否则取懒连接的默认池。
// logic 里统一用它，事务才不会漏；纯转发服务不要调它。
func (s *ServiceContext) DBFrom(ctx context.Context) *gorm.DB {
	return xdao.DB(ctx)
}
