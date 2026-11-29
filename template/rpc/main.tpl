// Code scaffolded by goctl. Safe to edit.
//
// 本模板已接入 xrpc：服务端统一把 xerr 转成 gRPC status、panic 兜成 Internal、
// requestId 写进 ctx；DB 可选，Dsn 为空就不连库。

package main

import (
	"flag"
	"strings"
	"time"

	{{.imports}}

	"github.com/291700351/brick-go/pkg/xdao"
	"github.com/291700351/brick-go/pkg/xrpc"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"gorm.io/gorm"
)

var configFile = flag.String("f", "etc/{{.serviceName}}.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	// 与 api 模板同一套 xdao.Config 字段；只做计算/转发的 rpc 可以不配 Dsn。
	var db *gorm.DB
	if strings.TrimSpace(c.DB.Dsn) != "" {
		db = xdao.MustNew(xdao.Config{
			Dsn:                c.DB.Dsn,
			MaxOpenConns:       c.DB.MaxOpenConns,
			MaxIdleConns:       c.DB.MaxIdleConns,
			ConnMaxLifetime:    time.Duration(c.DB.ConnMaxLifetime) * time.Second,
			LogLevel:           c.DB.LogLevel,
			SlowThreshold:      time.Duration(c.DB.SlowThresholdMs) * time.Millisecond,
			TablePrefix:        c.DB.TablePrefix,
			IgnoreNotFoundError: c.DB.IgnoreNotFoundError,
			OpLog:              strings.EqualFold(c.DB.LogLevel, "debug"),
		})
		defer func() {
			if sqlDB, err := db.DB(); err == nil {
				_ = sqlDB.Close()
			}
		}()
	}

	ctx := svc.NewServiceContext(c, db)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
{{range .serviceNames}}       {{.Pkg}}.Register{{.GRPCService}}Server(grpcServer, {{.ServerPkg}}.New{{.Service}}Server(ctx))
{{end}}		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	// 必须在 Start 之前加：业务错误、panic、requestId 都在这里统一。
	s.AddUnaryInterceptors(xrpc.UnaryServerInterceptor())
	defer s.Stop()

	logx.Infof("Starting rpc server at %s...", c.ListenOn)
	s.Start()
}
