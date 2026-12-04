// Package xresp 定义统一响应体：{code, msg, data, requestId}。
//
// 成功走 xresp.Ok，失败走 xresp.Fail（参数是 xerr 的错误），分页用 xresp.NewPage。
// 响应体形状是前后端的契约，改这里等于改协议，别在业务里自己拼 map。
package xresp
