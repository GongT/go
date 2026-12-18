package creation

import (
	"errors"
	"fmt"
)

type ErrorTemplate struct {
	message string
}

// CreateTemplate 创建一个错误模板，用于生成带有固定格式消息的错误对象
func CreateTemplate(message string) *ErrorTemplate {
	return &ErrorTemplate{message}
}

// [NewAnonymous]
func (t *ErrorTemplate) New(args ...any) Error {
	return t.NewSkip(1, args...)
}
func (t *ErrorTemplate) NewSkip(add int, args ...any) Error {
	err := NewAnonymousSkip(add+1, t.message, args...)
	err.AlsoBe(t)
	return err
}

func (t *ErrorTemplate) Extend(e error, args ...any) Error {
	return t.ExtendSkip(1, e, args...)
}

// ExtendSkip 将err用template提前定义的错误包装起来
//   - add: 调用栈起始深度，只对新记录生效
//   - e: 如果为nil，则直接返回nil
//
// 此error的字符串将被用于 [fmt.Sprintf] 格式化
func (t *ErrorTemplate) ExtendSkip(add int, e error, args ...any) Error {
	if e == nil {
		return nil
	}
	if errors.Is(e, t) {
		return ConvertSkip(1+add, e) // 实际e几乎一定是Error，但以防万一
	}
	msg := fmt.Sprintf(t.message, args...)
	err := ExtendSkip(add+1, e, msg)
	err.AlsoBe(t)
	return err
}

func (t *ErrorTemplate) Error() string {
	return t.message
}
