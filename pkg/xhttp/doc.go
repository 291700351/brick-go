// Package xhttp 是 go-zero rest 的补充层：统一响应、参数绑定、JWT、CORS、访问日志。
//
// 每个文件各管一件事：
//   - handler.go   xhttp.Handle 把 (Resp, error) 包成统一响应体，错误走 xerr
//   - bind.go      xhttp.Bind 校验 path/header/body 并绑到请求结构体
//   - jwt.go       JWTAuth 中间件 + ClaimsToCtx，把 userId/role 写进 ctx
//   - cors.go      CORS 中间件，默认允许全部来源、按需收紧
//   - requestid.go 生成/透传 x-request-id
//   - accesslog.go 访问日志（方法、路径、状态码、耗时、requestId）
package xhttp
