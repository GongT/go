package helpers

import (
	"iter"

	"github.com/gongt/go/x/errors/internal/readers"
)

// IterReasonChain 遍历错误对象的 reason 链，依次 yield 每个错误对象
func IterReasonChain(err error) iter.Seq[error] {
	return func(yield func(error) bool) {
		for e := range IterTree(err) {
			if r, ok := e.(readers.WithReason); ok {
				if r.Reason() != nil {
					if !yield(r.Reason()) {
						return
					}
				}
			}
		}
	}
}

// GetReason 从错误对象中提取 Reason()
func GetReason(err error) (reason error, found bool) {
	for e := range IterReasonChain(err) {
		return e, true
	}
	return nil, false
}

// RootReason 从错误对象中提取最根本的 Reason()
func RootReason(err error) (reason error, found bool) {
	var last error
	for e := range IterReasonChain(err) {
		last = e
	}
	if last != nil {
		return last, true
	}
	return nil, false
}
