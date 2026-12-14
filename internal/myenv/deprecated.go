package myenv

import (
	"fmt"

	"github.com/gongt/go/internal/assertion"
)

// Deprecated: use [assertion.Ok]
func Assert(condition bool, message string, args ...any) {
	assertion.Ok(condition, fmt.Sprintf(message, args...))
}

// Deprecated: use [assertion.BunchOfPointers]
func AssertPtr(pairs ...any) {
	assertion.BunchOfPointers(pairs...)
}

// Deprecated: use [assertion.NoError]
func AssertErr(e error) {
	assertion.NoError(e, "不应出错")
}
