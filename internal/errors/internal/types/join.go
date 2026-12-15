package types

import (
	"strings"

	"github.com/gongt/go/internal/errors/errchain"
	"github.com/gongt/go/internal/errors/internal"
	"github.com/gongt/go/internal/types/stacktrace"
)

var _ internal.EE = (*ErrorObjectJoined)(nil)
var _ errchain.Separatable = (*ErrorObjectJoined)(nil)

type ErrorObjectJoined struct {
	self ErrorObjectBase

	errs []error
}

func (e *ErrorObjectJoined) Unwrap() []error {
	return e.errs
}

func (e *ErrorObjectJoined) Error() string {
	sb := strings.Builder{}
	sb.WriteString(e.self.Error())
	sb.WriteByte(':')
	for _, err := range e.errs {
		sb.WriteString("\n  - ")
		sb.WriteString(err.Error())
	}
	return sb.String()
}

func (e *ErrorObjectJoined) OverrideMessage(message string) internal.EE {
	e.self.OverrideMessage(message)
	return e
}
func (e *ErrorObjectJoined) StackTrace() stacktrace.StackTraceArray {
	return e.self.StackTrace()
}
func (e *ErrorObjectJoined) Details() map[string]any {
	return e.self.Details()
}
func (e *ErrorObjectJoined) DetailsCreate() map[string]any {
	return e.self.DetailsCreate()
}
func (e *ErrorObjectJoined) WithDetails(detail_pairs ...any) internal.EE {
	e.self.WithDetails(detail_pairs...)
	return e
}
func (e *ErrorObjectJoined) SetDetails(details map[string]any) internal.EE {
	e.self.SetDetails(details)
	return e
}
func (e *ErrorObjectJoined) SetDetail(key string, value any) internal.EE {
	e.self.SetDetail(key, value)
	return e
}

func (e *ErrorObjectJoined) Is(target error) bool {
	return e.self.Is(target)
}

func (e *ErrorObjectJoined) AlsoBe(t error) internal.EE {
	e.self.AlsoBe(t)
	return e
}
