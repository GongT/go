// @exported

package errors

import (
	"fmt"

	"github.com/gongt/go/x/errors/internal/creation"
)

type ErrorTemplate = *creation.ErrorTemplate
type Error = creation.Error

func NewAnonymous(message string, args ...any) Error {
	return creation.NewAnonymousSkip(1, message, args...)
}

func NewTemplate(message string) ErrorTemplate {
	return creation.CreateTemplate(message)
}

// 如果err不是本库的错误类型，则包装它
func Convert(err error) creation.Error {
	return creation.ConvertSkip(1, err)
}

// Extend 在err前面加上message
func Extend(err error, message string, args ...any) creation.Error {
	if err == nil {
		return nil
	}
	return creation.ExtendSkip(1, err, fmt.Sprintf(message, args...))
}

func Join(errs ...error) creation.Error {
	return creation.JoinSkip(1, errs)
}

func JoinExtend(message string, errs ...error) creation.Error {
	return creation.JoinMessageSkip(1, message, errs, false)
}

func Concat(errs []error, message string, args ...any) creation.Error {
	if len(args) != 0 {
		message = fmt.Sprintf(message, args...)
	}
	return creation.JoinMessageSkip(1, message, errs, false)
}
