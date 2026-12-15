package writers

import (
	"github.com/gongt/go/internal/std/stacktrace"
)

type StackTraceEditor interface {
	stacktrace.StackTrace

	// ReplaceStackTrace 替换栈信息，返回this
	ReplaceStackTrace(stack stacktrace.StackTraceArray) ErrorEditable
}

var _ StackTraceEditor = (*ErrorImpl)(nil)

// StackTrace implements [stacktrace.StackTrace].
func (s *ErrorImpl) StackTrace() stacktrace.StackTraceArray {
	return s.StackArray
}

// ReplaceStackTrace implements [StackTraceEditor].
func (s *ErrorImpl) ReplaceStackTrace(stack stacktrace.StackTraceArray) ErrorEditable {
	s.StackArray = stack
	return s
}
