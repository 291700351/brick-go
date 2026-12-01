package xerr

// 已知错误的映射表：把项目里"有业务含义但还没包成 *Error"的错误
// （哨兵 error、gorm/pb 的错误类型、固定文案）显式登记成对外错误，
// 未登记的仍然归为 CodeInternal —— 默认不泄露内部细节这条边界不变。
//
// 用法（放在 main 或 internal/errmap 的 init 里，全局只注册一次）：
//
//	xerr.Register(ErrUserNotFound, xerr.New(xerr.CodeNotFound, "用户不存在"))
//	xerr.RegisterType[*json.UnmarshalTypeError](xerr.ErrParamInvalid)
//	xerr.RegisterMessage("record not found", xerr.ErrRecordNotFound) // 兜底，慎用
//
// 注册后无需改任何调用点：xresp.Fail / xerr.Cause / xerr.Code 都会自动命中。

import (
	"errors"
	"sync"
	"sync/atomic"
)

type rule struct {
	match  func(error) bool
	target *Error
}

var (
	regMu   sync.Mutex
	regPath atomic.Pointer[[]rule]
)

func register(r rule) {
	regMu.Lock()
	defer regMu.Unlock()

	old := regPath.Load()
	next := make([]rule, 0, 1)
	if old != nil {
		next = append(next, (*old)...)
	}
	next = append(next, r)
	regPath.Store(&next)
}

// Register 登记一个哨兵错误：errors.Is(err, known) 成立就换成 target。
//
// 只对非 *xerr.Error 的哨兵有意义——*Error 本身已经能按业务码匹配，无需注册。
// 同一错误登记多次时以先登记的为准（先匹配先生效），避免后来者悄悄改语义。
func Register(known error, target *Error) {
	if known == nil || target == nil {
		return
	}
	register(rule{
		match:  func(err error) bool { return errors.Is(err, known) },
		target: target,
	})
}

// RegisterType 按错误类型登记（errors.As）：适合 SDK 返回的类型化错误。
//
//	xerr.RegisterType[*json.UnmarshalTypeError](xerr.ErrParamInvalid)
//	xerr.RegisterType[*gorm.MySQLError](xerr.ErrInternal)
func RegisterType[T error](target *Error) {
	if target == nil {
		return
	}
	var zero T
	register(rule{
		match:  func(err error) bool { return errors.As(err, &zero) },
		target: target,
	})
}

// RegisterMessage 按错误文案精确登记，兜住"每次 errors.New 同一句话"的老代码。
//
// 文案一改映射就失效，只建议在收尾阶段把存量错误接进统一响应时用；
// 能改成哨兵 error 的，优先用 Register。
func RegisterMessage(msg string, target *Error) {
	if msg == "" || target == nil {
		return
	}
	register(rule{
		match:  func(err error) bool { return err.Error() == msg },
		target: target,
	})
}

// Map 把已登记的错误换成目标 *Error；已是 *Error 的原样返回；未登记的原样返回。
// 需要"未登记也归一成系统错误"的场景用 Cause。
func Map(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := errors.AsType[*Error](err); ok && e != nil {
		return e
	}
	if e := lookup(err); e != nil {
		return e
	}
	return err
}

// lookup 按注册顺序找第一个命中的规则。
func lookup(err error) *Error {
	rules := regPath.Load()
	if rules == nil {
		return nil
	}
	for _, r := range *rules {
		if r.match(err) {
			return r.target
		}
	}
	return nil
}

// ResetRegistry 清空注册表，只给测试用（生产调用会丢映射）。
func ResetRegistry() {
	regMu.Lock()
	defer regMu.Unlock()
	regPath.Store(nil)
}
