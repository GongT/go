package helpers

import "github.com/gongt/go/internal/std/stacktrace"

// FindStackTrace 从错误中查找调用栈，如果没有找到则返回 nil
//   - err 可以为 nil
func FindStackTrace(err error) stacktrace.StackTrace {
	for err := range IterTree(err) {
		if st, ok := err.(stacktrace.StackTrace); ok {
			return st
		}
	}
	return nil
}
