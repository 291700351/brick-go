package xerr

import "net/http"

// 公共业务码区间约定，便于排障时一眼看出错误来源。
const (
	CodeOK              = 0
	CodeParamInvalid    = 10001
	CodeParamMissing    = 10002
	CodeParamTypeError  = 10003
	CodeUnauthorized    = 20001
	CodeInvalidCred     = 20002
	CodeForbidden       = 20003
	CodeAccountDisabled = 20004
	CodeNotFound        = 30001
	CodeConflict        = 30002
	CodeTooManyRequests = 42901
	CodeInternal        = 50000
	CodeBadGateway      = 50200
)

// 常用错误，业务层直接 return。
var (
	// ErrParamInvalid  参数相关
	ErrParamInvalid = WithStatus(CodeParamInvalid, http.StatusBadRequest, "参数错误")
	// ErrParamMissing 缺少必要参数
	ErrParamMissing = WithStatus(CodeParamMissing, http.StatusBadRequest, "缺少必要参数")

	// ErrUnauthorized 认证 / 权限（401/403 让客户端走登录态失效逻辑）
	ErrUnauthorized = WithStatus(CodeUnauthorized, http.StatusUnauthorized, "登录已过期，请重新登录")
	// ErrInvalidCred 认证失败（用户名/密码错误）
	ErrInvalidCred = New(CodeInvalidCred, "手机号或密码错误")
	// ErrForbidden 权限不足
	ErrForbidden = WithStatus(CodeForbidden, http.StatusForbidden, "没有操作权限")
	// ErrAccountDisabled 账号被禁用
	ErrAccountDisabled = New(CodeAccountDisabled, "账号已被禁用，请联系管理员")

	// ErrRecordNotFound 业务
	ErrRecordNotFound = New(CodeNotFound, "数据不存在")
	ErrConflict       = New(CodeConflict, "数据已存在或状态冲突")

	// ErrTooManyRequests 系统
	ErrTooManyRequests = WithStatus(CodeTooManyRequests, http.StatusTooManyRequests, "请求过于频繁，请稍后再试")
	ErrInternal        = WithStatus(CodeInternal, http.StatusInternalServerError, "服务器开小差了，请稍后重试")
	// ErrNotImplemented 功能暂未开放
	ErrNotImplemented = WithStatus(50100, http.StatusNotImplemented, "功能暂未开放")
)
