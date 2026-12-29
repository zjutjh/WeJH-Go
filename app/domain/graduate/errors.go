package graduate

import "errors"

var (
	// ErrWrongPassword 表示统一身份认证账号或密码错误（对应 Funnel 412）。
	ErrWrongPassword = errors.New("graduate: wrong oauth username or password")
	// ErrSessionExpired 表示 Funnel 研究生会话过期或无效（对应 Funnel 414）。
	ErrSessionExpired = errors.New("graduate: funnel session expired or invalid")
	// ErrOAuthNotUpdate 表示统一身份认证密码未更新（对应 Funnel 416）。
	ErrOAuthNotUpdate = errors.New("graduate: oauth password not updated")
	// ErrServiceUnavailable 表示研究生教务服务或上游 Funnel 不可用/超时（对应 Funnel 417 及 5xx/网络异常）。
	ErrServiceUnavailable = errors.New("graduate: service unavailable")
	// ErrInvalidParam 表示请求参数非法。
	ErrInvalidParam = errors.New("graduate: invalid parameter")
	// ErrIdentityNotVerified 表示未查询到有效的在读本科或研究生学籍。
	ErrIdentityNotVerified = errors.New("graduate: identity not verified")
	// ErrAccountAlreadyBound 表示微信或学号已绑定其他账号。
	ErrAccountAlreadyBound = errors.New("graduate: account already bound")
)
