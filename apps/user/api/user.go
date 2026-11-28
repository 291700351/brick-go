// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2
//
// 本模板已接入 xresp：框架内部错误（404/405、超时、熔断、限流、参数解析）也走统一响应体。

package main

import (
	"flag"
	"fmt"
	"net/http"

	"api/internal/config"
	"api/internal/handler"
	"api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"

	"github.com/icelee/brick_server/pkg/xerr"
	"github.com/icelee/brick_server/pkg/xresp"
	"github.com/zeromicro/go-zero/rest/httpx"
)

var configFile = flag.String("f", "etc/user-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf,
		// 路由没命中时 go-zero 默认吐纯文本 404，前端无法按 code 分支，
		// 这里换成统一响应体。（注：engine 会强制把状态写回 404，405 也按 404 返回）
		rest.WithNotFoundHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			xresp.Fail(w, r, xerr.WithStatus(xerr.CodeNotFound, http.StatusNotFound, "接口不存在"))
		})),
	)
	defer server.Stop()

	// 兜住框架自己产生的 error，保证响应体与业务接口同构
	httpx.SetErrorHandlerCtx(xresp.ErrorHandlerCtx)

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
