// Code scaffolded by goctl. Safe to edit.
// goctl {{.version}}
//
// 本模板已接入 brick_server：DB 连接、dao、事务都在这里，生成即可用。
// 依赖 goctl >= 1.8 提供的 projectPkg 模板变量；低版本渲染会报 "map has no entry for key"。

package svc

import (
	"context"
	"strings"
	"time"

	{{.configImport}}
	"{{.projectPkg}}/internal/dao"
	"{{.projectPkg}}/internal/query"

	"github.com/icelee/brick_server/pkg/xdao"
	"github.com/icelee/brick_server/pkg/xhttp"
	"github.com/icelee/brick_server/pkg/xjwt"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/gorm"
)

// ServiceContext 全局依赖容器：只放长生命周期的东西（连接、query）。
// 请求级的东西（dao、repo、事务）一律按 ctx 现取，不落到字段上——字段缓存会串请求。
type ServiceContext struct {
	Config {{.config}}
	{{.middleware}}

	// JWTAuth 校验 Authorization 头，并把 userId / role 写进 ctx：
	// logic 里 xctx.UserID(l.ctx)、xctx.Role(l.ctx) 直接取，不用再解一遍 token。
	// 只有 api 里声明 jwt: JwtAuth 的路由组会挂它。
	JWTAuth rest.Middleware

	db    *gorm.DB     // 事务入口，不对外
	query *query.Query // 连接池入口，不对外
}

func NewServiceContext(c {{.config}}) *ServiceContext {
	db := xdao.MustNew(xdao.Config{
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
		db:     db,
		query:  query.Use(db),
	}
}

// resolveQuery ctx 里有事务就用事务，否则走连接池。
func (s *ServiceContext) resolveQuery(ctx context.Context) *query.Query {
	if tx, ok := txFrom(ctx); ok {
		return query.Use(tx)
	}
	return s.query
}

// DAO 单次请求的数据访问入口（dao.Session，由 tools/gen 生成），给 repo 层用；
// logic 不该直接拿，避免业务代码越过 repo 直接查表。
func (s *ServiceContext) DAO(ctx context.Context) *dao.Session {
	return dao.NewSession(ctx, s.resolveQuery(ctx))
}

// Transaction 事务入口：回调里的 ctx 已绑定事务，DAO(ctx) / XxxRepo(ctx) 自动落到同一事务。
// 已在事务中再次调用会直接复用外层，不会开嵌套 savepoint。
func (s *ServiceContext) Transaction(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := txFrom(ctx); ok {
		return fn(ctx)
	}
	return xdao.Tx(ctx, s.db, func(tx *gorm.DB) error {
		return fn(withTx(ctx, tx))
	})
}

// txKey 是 ctx 里存事务句柄的私有 key，外面拿不到，不会和别的包撞。
type txKey struct{}

func withTx(ctx context.Context, tx *gorm.DB) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

// txFrom 取当前 ctx 绑定的事务；不在事务里返回 false。
func txFrom(ctx context.Context) (*gorm.DB, bool) {
	if ctx == nil {
		return nil, false
	}
	tx, ok := ctx.Value(txKey{}).(*gorm.DB)
	return tx, ok && tx != nil
}
