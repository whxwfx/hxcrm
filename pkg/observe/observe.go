// Package observe 让底层存储上报事件，而不依赖指标包。钩子在开始处理请求前设置一次；未设置时调用为空操作。
package observe

import "sync/atomic"

type pair func(a, b string)
type single func(a string)

var (
	auditHook atomic.Pointer[pair]
	loginHook atomic.Pointer[single]
)

// SetAudit 登记已写入安全事件的观察者（事件类型、结果）。
func SetAudit(f func(eventType, result string)) {
	p := pair(f)
	auditHook.Store(&p)
}

// SetLogin 登记已写入登录尝试的观察者（结果）。
func SetLogin(f func(result string)) {
	p := single(f)
	loginHook.Store(&p)
}

// Audit 在安全事件 INSERT 成功后调用。事务随后回滚时计数仍会增加，这种情况很少见。
func Audit(eventType, result string) {
	if p := auditHook.Load(); p != nil {
		(*p)(eventType, result)
	}
}

// Login 在登录尝试 INSERT 成功后调用。
func Login(result string) {
	if p := loginHook.Load(); p != nil {
		(*p)(result)
	}
}
