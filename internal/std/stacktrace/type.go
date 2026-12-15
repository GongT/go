package stacktrace

const MAX_STACK_DEPTH = 32

type StackTraceArray = []uintptr

type StackTrace interface {
	// 返回错误栈
	//
	// 可能是 nil，这个接口比较底层，通常不应该用到
	StackTrace() StackTraceArray
}
