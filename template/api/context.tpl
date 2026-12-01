// Code scaffolded by goctl. Safe to edit.
// goctl {{.version}}
//
// 本模板已接入 brick：DB 连接在这里建立并注册为进程默认连接池；
// DAO / Transaction 由 brick gen 生成（internal/svc/dao_gen.go），
// 所以本文件不写这两个方法，模板升级时也不会和生成物打架。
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
	// MustNew 建立连接池并注册为进程默认：brick gen 生成的 DAO / Transaction 从这里取连接。
	// 多库场景用 xdao.SetDefault(db) 显式指定当前要用的那个。
	xdao.MustNew(xdao.Config{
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
