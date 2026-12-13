package assertion

import (
	"github.com/gongt/go/x/errors"
)

var ErrAssertionFailed = errors.NewAnonymous("断言失败")

func Assert(condition bool, message string) {
	if !condition {
		panic(errors.NewInstance(ErrAssertionFailed, message))
	}
}

// AssertEquals 断言 expected 与 actual 相等
func AssertEquals[T comparable](expected, actual T, message string) {
	if expected != actual {
		panic(errors.NewInstance(ErrAssertionFailed, message).WithDetails(
			"kind", "equality",
			"expected", expected,
			"actual", actual,
		))
	}
}

// AssertNotEquals 断言 expected 与 actual 不相等
func AssertNotEquals[T comparable](expected, actual T, message string) {
	if expected == actual {
		panic(errors.NewInstance(ErrAssertionFailed, message).WithDetails(
			"kind", "inequality",
			"expected", expected,
			"actual", actual,
		))
	}
}

// AssertNil 断言 value 为 nil
func AssertNil(value any, message string) {
	if value != nil {
		panic(errors.NewInstance(ErrAssertionFailed, message).WithDetails(
			"kind", "nil",
			"pointer", value,
		))
	}
}

// AssertNotNil 断言 value 不为 nil
func AssertNotNil(value any, message string) {
	if value == nil {
		panic(errors.NewInstance(ErrAssertionFailed, message).WithDetails(
			"kind", "not_nil",
			"pointer", value,
		))
	}
}

// AssertNoError 断言 err 为 nil
func AssertNoError(err error, message string) {
	if err != nil {
		panic(errors.ExtendWith(err, ErrAssertionFailed, message).WithDetails("kind", "error"))
	}
}
