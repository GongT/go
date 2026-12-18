package readers

import stacktrace "github.com/gongt/go/internal/std/stacktrace"

type Error interface {
	error

	Detailer
	WithReason
	stacktrace.StackTrace
	MessageMasked
	Is
}

type CodeStore interface {
	// GetCode 返回错误码及其存在性标志
	GetCode() (int, bool)
}

type Typed interface {
	// Type 返回错误的类型标识，用于调试
	Type() string
}
