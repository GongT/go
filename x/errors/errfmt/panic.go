package errfmt

import (
	"fmt"

	stacktrace "github.com/gongt/go/internal/std/stacktrace"
	"github.com/gongt/go/x/errors/internal/helpers"
)

// PanicBox 包裹一个错误，如果它实现了 [stacktrace.StackTrace] 接口，则Error()会打印堆栈信息，如没有实现则不会被包裹。
// 这会在最终的错误输出中显示堆栈信息，
// 无法避免panic本身也打印堆栈信息
//
// 可使用 core.Unwrap() 获取原始错误
type panicBox struct {
	error
}

func (p *panicBox) Error() string {
	return p.error.Error()
}

func (p *panicBox) Unwrap() error {
	return p.error
}

// Panic 如果err不为nil，以 [panicBox] 方式抛出异常
func Panic(data any) {
	if data == nil {
		return
	}

	var err error
	if er, ok := data.(error); ok {
		err = er
	} else {
		err = fmt.Errorf("%v", data)
	}

	if strace := helpers.FindStackTrace(err).StackTrace(); len(strace) > 0 {
		panic(&panicBox{err})
	} else {
		panic(stacktrace.EnsureTraceSkip(err, 1))
	}
}
