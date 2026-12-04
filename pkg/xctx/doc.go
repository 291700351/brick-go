// Package xctx 把请求级元数据挂在 context 上：requestId、userId、role。
//
// 框架内部（xhttp 的中间件、xrpc 的拦截器）和业务代码共用同一组 key，
// 服务不用自己发明 context key，也不会出现"A 中间件写、B 逻辑读不到"的情况。
//
//	id := xctx.RequestId(ctx)   // 没有就返回空串，不会 panic
//	uid := xctx.UserID(ctx)     // 0 表示未登录
package xctx
