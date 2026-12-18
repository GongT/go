package writers

import (
	"fmt"

	stacktrace "github.com/gongt/go/internal/std/stacktrace"
	"github.com/gongt/go/x/errors/internal/readers"
	"github.com/gongt/go/x/ifaces/ifaces_stream"
)

// ErrorEditable 最完整的错误对象接口
type ErrorEditable interface {
	DetailsWriter
	ReasonWriter
	StackTraceEditor
	MessageWriter
	TypesAppender
}

// LimitedUsageError 用户侧可用API
type LimitedUsageError interface {
	DetailsWriter
	ReasonWriter
	stacktrace.StackTrace
	MessageWriter
	TypesAppender

	readers.CodeStore
	readers.Typed

	// SetCode 设置Details里的错误码（code字段），然后返回原本的值
	SetCode(code int) int
}

var _ LimitedUsageError = (*ErrorImpl)(nil)
var _ ErrorEditable = (*ErrorImpl)(nil)

type ThisType = LimitedUsageError

// ErrorImpl 错误扩展功能的实现，但不实现error本身，需要通过组合使用
// # 不能实现/覆盖 Error() 方法
//
// 子类型通常需要实现 Unwrap()
type ErrorImpl struct {
	// Type 用于调试标识，不会输出
	TypeName      string
	DetailRecords map[string]any // 详细信息记录，当前对象专用，不可以赋值给其他ErrorImpl
	StackArray    stacktrace.StackTraceArray
	CauseReason   error
	CodeStore     struct {
		Code int
		ok   bool
	}
	OtherTypes     []error
	CurrentMessage string
	ErrorSlot      error // [MessageWriter] 使用，子类型真正实现 Error() 的方法
}

func (e *ErrorImpl) Type() string {
	if e.TypeName != "" {
		return e.TypeName
	}
	return "Unknown"
}

func (m *ErrorImpl) Format(s fmt.State, verb rune) {
	w := func(str string) {
		s.Write([]byte(str))
	}
	if verb == 'v' {
		w(m.TypeName)
		w(": ")
		if m.CurrentMessage != "" {
			w(m.CurrentMessage)
			if s.Flag('+') {
				w(" (")
				w(m.OriginalError())
				w(")\n")
			}
		} else {
			w(m.OriginalError())
		}

		if s.Flag('+') {
			stacktrace.FormatStackTraceDefault(ifaces_stream.ModernizeWriter(s), m.StackArray)
		}

		if !s.Flag('#') {
			return
		}
		w("\n")

		w("Details:\n")
		for k, v := range m.DetailRecords {
			w(fmt.Sprintf("  * %s: %v\n", k, v))
		}
	} else {
		w(m.Error())
	}
}
