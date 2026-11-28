package xhttp

import (
	"net/http"
	"strings"

	"github.com/zeromicro/go-zero/rest"
)

// CorsOption 跨域配置。
//
// go-zero 的 rest 自带 CORS 路由包装，能在路由之前处理 OPTIONS 预检，
// 因此这里直接复用 rest.WithCustomCors，而不是自己写中间件
// （自定义中间件挂在 server.Use 上时，OPTIONS 已经先被路由拦掉了）。
func CorsOption(origins []string, allowCredentials bool, exposeHeaders []string) rest.RunOption {
	return rest.WithCustomCors(
		func(h http.Header) {
			if allowCredentials {
				h.Set("Access-Control-Allow-Credentials", "true")
			}
			if len(exposeHeaders) > 0 {
				h.Set("Access-Control-Expose-Headers", strings.Join(exposeHeaders, ","))
			}
			// 预检结果缓存一天，减少 OPTIONS 次数
			h.Set("Access-Control-Max-Age", "86400")
		},
		nil,
		origins...,
	)
}
