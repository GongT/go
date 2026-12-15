package stacktrace

import (
	"fmt"
	"iter"
	"runtime"
	_ "unsafe"
)

// CaptureStackTrace 抓取当前调用栈
//
//   - skip: 跳过的帧数，自动+2，即会跳过 runtime.Callers 和 CaptureStackTrace
//   - cap: 最大深度，如果<=0，则使用默认值 [MAX_STACK_DEPTH]
func CaptureStackTrace(skip int, cap int) StackTraceArray {
	if cap <= 0 || cap > MAX_STACK_DEPTH {
		cap = MAX_STACK_DEPTH
	}
	pcs := make(StackTraceArray, cap)

	// 2: 跳过 runtime.Callers 和 CaptureStackTrace
	n := runtime.Callers(skip+2, pcs)
	return pcs[:n]
}

type Iter = iter.Seq2[runtime.Frame, uint]

// IterateStack 迭代每一帧
//
// 根据文档，迭代过程中禁止修改stack（虽然这种情况几乎不可能出现）
func IterateStack(stack StackTraceArray) Iter {
	return IterateFrames(runtime.CallersFrames(stack))
}

// IterateFrames 把runtime.CallersFrames的返回值转换成迭代器，第二个值为帧索引
func IterateFrames(frames *runtime.Frames) Iter {
	return func(yield func(runtime.Frame, uint) bool) {
		var index uint
		for {
			frame, more := frames.Next()
			if frame.PC == 0 {
				// frames.Next()返回的frame.PC为0表示没有更多帧
				// 正常来讲应该不可能发生
				return
			}
			if !yield(frame, index) || !more {
				return
			}
			index++
		}
	}
}

// DetectPanicPath 检测调用栈中是否存在 panic() 调用
func DetectPanicPath(stack StackTraceArray) bool {
	for frame := range IterateStack(stack) {
		if frame.Func != nil && frame.Func.Name() == "runtime.gopanic" {
			// println("栈中检测到 panic() 调用", frame.PC)
			return true
		}
	}
	return false
}

// Trace 打印调用栈信息，用于调试
func Trace(message string, args ...any) {
	fmt.Printf(message+"\n", args...)
	// 打印调用栈
	stack := CaptureStackTrace(1, 0)
	for frame := range IterateStack(stack) {
		fmt.Printf("\t%s:%d %s\n", frame.File, frame.Line, frame.Function)
	}
}
