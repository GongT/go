package creation

import (
	stacktrace "github.com/gongt/go/internal/std/stacktrace"
	"github.com/gongt/go/x/errors/internal/helpers"
	"github.com/gongt/go/x/errors/internal/writers"
)

type control = writers.ErrorImpl
type Error = writers.LimitedUsageError

func cloneStack(r *control, input error, add int) {
	if st, ok := input.(stacktrace.StackTrace); ok {
		// 如果父错误已经包含调用栈，则直接复制它
		r.StackArray = st.StackTrace()
		if len(r.StackArray) > 0 {
			return
		}
	}

	// 尝试递归寻找
	if st := helpers.FindStackTrace(input); st != nil {
		r.StackArray = st.StackTrace()
		return
	}

	// 还是没有，记录当前
	r.StackArray = stacktrace.CaptureStackTrace(add+1, 0)
}
