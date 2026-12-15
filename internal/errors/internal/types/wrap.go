package types

import (
	"fmt"

	"github.com/gongt/go/internal/errors/errchain"
	"github.com/gongt/go/internal/errors/internal"
	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/internal/types/stacktrace"
)

var _ internal.EE = (*ErrorObjectWrapped)(nil)
var _ errchain.Unwrapable = (*ErrorObjectWrapped)(nil)

type ErrorObjectWrapped struct {
	base ErrorObjectBase

	context string
}

func (e *ErrorObjectWrapped) Unwrap() error {
	return &e.base
}

func (e *ErrorObjectWrapped) Error() string {
	if e.context == "" {
		return e.base.Error()
	}
	return fmt.Sprintf("%s: %s", e.context, e.base.Error())
}

func (e *ErrorObjectWrapped) OverrideMessage(message string) internal.EE {
	e.base.OverrideMessage(message)
	return e
}
func (e *ErrorObjectWrapped) StackTrace() stacktrace.StackTraceArray {
	return e.base.StackTrace()
}
func (e *ErrorObjectWrapped) Details() map[string]any {
	return e.base.Details()
}
func (e *ErrorObjectWrapped) DetailsCreate() map[string]any {
	return e.base.DetailsCreate()
}
func (e *ErrorObjectWrapped) WithDetails(detail_pairs ...any) internal.EE {
	e.base.WithDetails(detail_pairs...)
	return e
}
func (e *ErrorObjectWrapped) SetDetails(details map[string]any) internal.EE {
	e.base.SetDetails(details)
	return e
}
func (e *ErrorObjectWrapped) SetDetail(key string, value any) internal.EE {
	e.base.SetDetail(key, value)
	return e
}

func (e *ErrorObjectWrapped) Is(target error) bool {
	return e.base.Is(target)
}

func (e *ErrorObjectWrapped) AlsoBe(t error) internal.EE {
	e.base.AlsoBe(t)
	return e
}

// Wrap 包装一个错误对象，添加上下文信息和堆栈信息
// 参数:
//   - stackAdd: 用于调整堆栈捕获的层数，必须大于等于0
//   - err: 原始错误对象，不能为空
//   - forceStack: 是否强制捕获堆栈信息
//   - msg: 上下文信息的格式字符串
//   - args: 上下文信息的格式化参数
//
// 返回值:
//   - *ErrorObjectWrapped: 包含原始错误、上下文信息和堆栈信息的错误对象
func Wrap(stackAdd int, err error, forceStack bool, msg string, args []any) *ErrorObjectWrapped {
	myenv.Assert(stackAdd >= 0, "Wrap: stackAdd < 0")
	if err == nil {
		return nil
	}

	var stack stacktrace.StackTraceArray
	if forceStack {
		stack = stacktrace.CaptureStackTrace(1+stackAdd, 0)
	} else if tracer, ok := err.(stacktrace.StackTrace); ok {
		stack = tracer.StackTrace()
	} else {
		stack = stacktrace.CaptureStackTrace(1+stackAdd, 0)
	}

	if len(args) != 0 {
		msg = fmt.Sprintf(msg, args...)
	}

	return &ErrorObjectWrapped{
		base: ErrorObjectBase{
			err:   err,
			stack: stack,
		},
		context: msg,
	}
}
