package stacktrace

// defaultStackTrace 是 StackTrace 的 error 类型实现，用于为 error 对象添加栈信息。
type defaultStackTrace struct {
	err   error
	stack StackTraceArray
}

func (s *defaultStackTrace) Unwrap() error {
	return s.err
}

func (s *defaultStackTrace) Error() string {
	return s.err.Error()
}

// StackTrace implements [StackTrace].
func (s *defaultStackTrace) StackTrace() StackTraceArray {
	return s.stack
}

type errorStackTrace interface {
	error
	StackTrace
}

func EnsureTrace(err error) errorStackTrace {
	return EnsureTraceSkip(err, 1)
}

// EnsureTraceSkip 如果err没有栈信息，则为其添加
//   - add: 跳过的栈帧数量，默认在调用 EnsureTrace 的位置
func EnsureTraceSkip(err error, add int) errorStackTrace {
	if err == nil {
		return nil
	}
	if r, ok := err.(errorStackTrace); ok {
		return r
	}
	return &defaultStackTrace{
		err:   err,
		stack: CaptureStackTrace(add+1, -1),
	}
}
