package creation

import (
	"errors"
	"fmt"

	stacktrace "github.com/gongt/go/internal/std/stacktrace"
	"github.com/gongt/go/x/errors/internal/writers"
)

// NewAnonymous 是一个无 Unwrap() 的错误类型
func NewAnonymousSkip(add int, message string, args ...any) Error {
	if len(args) > 0 {
		message = fmt.Sprintf(message, args...)
	}

	r := &writers.ErrorImpl{
		TypeName:   "AnonymousError",
		StackArray: stacktrace.CaptureStackTrace(add+1, 0),
		ErrorSlot:  errors.New(message),
	}

	return r
}
