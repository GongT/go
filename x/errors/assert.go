package errors

import (
	"github.com/gongt/go/internal/assertion"
)

var ErrAssertionFailed = NewAnonymous("断言失败")

func init() {
	assertion.ReplaceEngine(&myAssertEngine{})
}

type myAssertEngine struct{}

// AssertFailed implements [assertion.engineType].
func (m *myAssertEngine) AssertFailed(message string) error {
	return NewInstance(ErrAssertionFailed, message)
}

// EqualsFailed implements [assertion.engineType].
func (m *myAssertEngine) EqualsFailed(expected any, actual any, message string) error {
	return NewInstance(ErrAssertionFailed, message).WithDetails(
		"kind", "equality",
		"expected", expected,
		"actual", actual,
	)
}

// UnequalsFailed implements [assertion.engineType].
func (m *myAssertEngine) UnequalsFailed(expected any, actual any, message string) error {
	return NewInstance(ErrAssertionFailed, message).WithDetails(
		"kind", "inequality",
		"expected", expected,
		"actual", actual,
	)
}

// Error implements [assertion.engineType].
func (m *myAssertEngine) Error(err error, message string) error {
	return ExtendWith(err, ErrAssertionFailed, message).WithDetails("kind", "error")
}

// NilFailed implements [assertion.engineType].
func (m *myAssertEngine) NilFailed(value any, message string) error {
	return NewInstance(ErrAssertionFailed, message).WithDetails(
		"kind", "nil",
		"pointer", value,
	)
}

// NotNilFailed implements [assertion.engineType].
func (m *myAssertEngine) NotNilFailed(value any, message string) error {
	return NewInstance(ErrAssertionFailed, message).WithDetails(
		"kind", "not_nil",
		"pointer", value,
	)
}
