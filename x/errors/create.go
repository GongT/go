// @exported

package errors

import (
	"fmt"

	"github.com/gongt/go/x/errors/internal/creation"
)

type ErrorTemplate = *creation.ErrorTemplate
type Error = creation.Error

// Deprecated: 使用 [Error] 代替
type E = creation.Error

// Deprecated: 使用 [Error] 代替
type EE = creation.Error

func NewAnonymous(message string, args ...any) Error {
	return creation.NewAnonymousSkip(1, message, args...)
}

func NewTemplate(message string) ErrorTemplate {
	return creation.CreateTemplate(message)
}

// NewT 是 [NewTemplate] 的别名
func NewT(message string) ErrorTemplate {
	return creation.CreateTemplate(message)
}

// 如果err不是本库的错误类型，则包装它
func Convert(err error) creation.Error {
	return creation.ConvertSkip(1, err)
}

// Deprecated: 使用 [Convert] 代替
func Ensure(err error) creation.Error {
	return creation.ConvertSkip(1, err)
}

func ExtendTrace(err error, message string, args ...any) creation.Error {
	if err == nil {
		return nil
	}
	return creation.ExtendSkip(1, err, fmt.Sprintf(message, args...))
}

func Join(errs ...error) creation.Error {
	return creation.JoinSkip(1, errs)
}

func JoinExt(message string, errs ...error) creation.Error {
	return creation.JoinMessageSkip(1, message, errs, false)
}

func Concat(errs []error, message string, args ...any) creation.Error {
	if len(args) != 0 {
		message = fmt.Sprintf(message, args...)
	}
	return creation.JoinMessageSkip(1, message, errs, false)
}
