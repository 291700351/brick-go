// Code scaffolded by goctl. Safe to edit.
// goctl {{.version}}
//
// 本模板已接入 brick：这里只登记 xdao 配置（懒连接，启动不建连接）；
// repo 手写在 internal/repo、只吃 ctx（事务与多库路由都从 ctx 走），跟 ServiceContext 无关，
// 所以本文件不放任何 DB 字段或仓储方法。
// 依赖 goctl >= 1.8 提供的 projectPkg 模板变量；低版本渲染会报 "map has no entry for key"。

package svc

import (
	"strings"
	"time"

	{{.configImport}}

	"github.com/291700351/brick-go/pkg/xdao"
	"github.com/291700351/brick-go/pkg/xhttp"
	"github.com/291700351/brick-go/pkg/xjwt"
	"github.com/zeromicro/go-zero/rest"
)

// ServiceContext 全局依赖容器：只放长生命周期的东西（连接、配置、中间件）。
// 请求级的东西（dao、repo、事务）一律按 ctx 现取，不落到字段上——字段缓存会串请求。
type ServiceContext struct {
	Config {{.config}}
	{{.middleware}}

	// JWTAuth 校验 Authorization 头，并把 userId / role 写进 ctx：
	// logic 里 xctx.UserID(l.ctx)、xctx.Role(l.ctx) 直接取，不用再解一遍 token。
	// 只有 api 里声明 jwt: JwtAuth 的路由组会挂它。
	JWTAuth rest.Middleware
}

func NewServiceContext(c {{.config}}) *ServiceContext {
	// Init 只登记配置、不建立连接：纯转发 rpc 的服务不配 DB.Dsn 也能启动，
	// 第一次真正用到 xdao.DB(ctx) / RunTx 时才连库。
	// 多库场景用 xdao.Register(name, db) 登记命名池，再用 xdao.WithDB(ctx, name) 选库。
	xdao.Init(xdao.Config{
		Driver:          c.DB.Driver,
		Dsn:             c.DB.Dsn,
		MaxOpenConns:    c.DB.MaxOpenConns,
		MaxIdleConns:    c.DB.MaxIdleConns,
		ConnMaxLifetime: time.Duration(c.DB.ConnMaxLifetime) * time.Second,
		LogLevel:        c.DB.LogLevel,
		SlowThreshold:   time.Duration(c.DB.SlowThresholdMs) * time.Millisecond,
		TablePrefix:     c.DB.TablePrefix,
		// debug 级别时顺带打开逐条 op 日志（op/表/行数/耗时）
		OpLog: strings.EqualFold(c.DB.LogLevel, "debug"),
	})

	jwtManager := xjwt.NewManager(xjwt.Config{
		Secret: c.JwtAuth.AccessSecret,
		Expire: int64(time.Duration(c.JwtAuth.AccessExpire) * time.Second),
	})

	return &ServiceContext{
		Config: c,
		{{.middlewareAssignment}}
		JWTAuth: xhttp.JWTAuth(jwtManager, xhttp.ClaimsToCtx),
	}
}
