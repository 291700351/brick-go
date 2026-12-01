// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2
//
// 本模板已接入 brick：这里只登记 xdao 配置（懒连接，启动不建连接）；
// DAO / repo 由 brick gen 生成在 internal/dao、internal/repo，跟 ServiceContext 无关。
// 依赖 goctl >= 1.8 提供的 projectPkg 模板变量；低版本渲染会报 "map has no entry for key"。

package svc

import (
	"strings"
	"time"

	"api/internal/config"

	"github.com/291700351/brick-go/pkg/xdao"
	"github.com/291700351/brick-go/pkg/xhttp"
	"github.com/291700351/brick-go/pkg/xjwt"
	"github.com/zeromicro/go-zero/rest"
)

// ServiceContext 全局依赖容器：只放长生命周期的东西（配置、中间件）。
// 请求级的东西（dao、repo、事务）一律按 ctx 现取，不落到字段上——字段缓存会串请求。
type ServiceContext struct {
	Config config.Config

	// JWTAuth 校验 Authorization 头，并把 userId / role 写进 ctx。
	JWTAuth rest.Middleware

	// JWT 登录签发用同一个 Manager，避免 logic 里再 new 一份。
	JWT *xjwt.Manager
}

func NewServiceContext(c config.Config) *ServiceContext {
	// Init 只登记配置、不建立连接：第一次真正用到 DAO / RunTx 时才连库。
	xdao.Init(xdao.Config{
		Dsn:             c.DB.Dsn,
		MaxOpenConns:    c.DB.MaxOpenConns,
		MaxIdleConns:    c.DB.MaxIdleConns,
		ConnMaxLifetime: time.Duration(c.DB.ConnMaxLifetime) * time.Second,
		LogLevel:        c.DB.LogLevel,
		SlowThreshold:   time.Duration(c.DB.SlowThresholdMs) * time.Millisecond,
		TablePrefix:     c.DB.TablePrefix,
		OpLog:           strings.EqualFold(c.DB.LogLevel, "debug"),
	})

	jwtManager := xjwt.NewManager(xjwt.Config{
		Secret: c.JwtAuth.AccessSecret,
		Expire: int64(time.Duration(c.JwtAuth.AccessExpire) * time.Second),
	})

	return &ServiceContext{
		Config:  c,
		JWT:     jwtManager,
		JWTAuth: xhttp.JWTAuth(jwtManager, xhttp.ClaimsToCtx),
	}
}
