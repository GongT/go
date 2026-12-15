package writers

import (
	"errors"

	"github.com/gongt/go/x/errors/internal/readers"
)

type TypesAppender interface {
	readers.Is

	// AlsoBe 添加额外的错误类型，返回this
	AlsoBe(others ...error) ErrorEditable
}

var _ TypesAppender = (*ErrorImpl)(nil)

// AlsoBe implements [TypesAppender].
func (a *ErrorImpl) AlsoBe(others ...error) ErrorEditable {
	a.OtherTypes = append(a.OtherTypes, others...)
	return a
}

// Is implements [readers.Is].
func (a *ErrorImpl) Is(err error) bool {
	for _, other := range a.OtherTypes {
		if errors.Is(err, other) {
			return true
		}
	}
	return false
}
