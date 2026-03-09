package errors

import "fmt"

var (
	ErrSuccess = NewError(0, "操作成功")

	// 系统级错误 1000-1999
	ErrInternal     = NewError(1000, "系统内部错误")
	ErrDatabase     = NewError(1001, "数据库操作失败")
	ErrCache        = NewError(1002, "缓存操作失败")
	ErrInvalidParam = NewError(1003, "参数错误")
	ErrNotFound     = NewError(1004, "资源不存在")
	ErrUnauthorized = NewError(1005, "未授权")
	ErrForbidden    = NewError(1006, "禁止访问")
	ErrTokenExpired = NewError(1007, "令牌已过期")
	ErrTokenInvalid = NewError(1008, "令牌无效")

	// 业务级错误按模块分段定义，示例：
	//   用户模块 2000-2999
	//   订单模块 3000-3999
)

// Error 统一错误结构
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"msg"`
	Err     error  `json:"-"`
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("code=%d, msg=%s, err=%v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("code=%d, msg=%s", e.Code, e.Message)
}

func (e *Error) Unwrap() error {
	return e.Err
}

func NewError(code int, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

func WithError(err error, code int, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

func WithCode(e *Error, message string) *Error {
	return &Error{
		Code:    e.Code,
		Message: message,
		Err:     e,
	}
}

func Is(err error, target *Error) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(*Error); ok {
		return e.Code == target.Code
	}
	return false
}
