package errors

// 本文件重新导出标准库 errors 包中用到的部分函数和类型

import stderrors "errors"

func Unwrap(err error) error {
	return stderrors.Unwrap(err)
}

// Is 判断 err 是否为 target 派生的错误
func Is(err error, target error) bool {
	return stderrors.Is(err, target)
}

// IsType 判断 err 是否为 E 类型的错误
func IsType[E error](err error) bool {
	_, ok := stderrors.AsType[E](err)
	return ok
}

// As 类似 [IsType]，相当于 IsType[reflect.TypeOf(target)](err)
func As(err error, target any) bool {
	return stderrors.As(err, target)
}

// AsType 将err转换成 E 类型或其派生类型
func AsType[E error](err error) (E, bool) {
	return stderrors.AsType[E](err)
}

var ErrUnsupported = stderrors.ErrUnsupported

func NewStd(message string) error {
	return stderrors.New(message)
}
