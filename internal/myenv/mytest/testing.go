// 注意: 此包中的函数仅用于go test测试环境，不能在普通代码中直接使用

package mytest

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/goforj/godump"
	"github.com/gongt/go/internal/myenv"
	stacktrace "github.com/gongt/go/internal/std/stacktrace"
	"github.com/gongt/go/x/ifaces"
	"github.com/gongt/go/x/ifaces/ifaces_stream"
)

func StartTesting(t testing.TB) func() {
	if !testing.Testing() {
		panic("RedirectDebugTesting仅用于go test测试")
	}
	log.SetOutput(t.Output())

	return func() {
		if r := recover(); r != nil {
			to := ifaces_stream.ModernizeWriter(t.Output())
			fmt.Fprintf(to, "测试发生panic:\n")
			if stacker, ok := r.(stacktrace.StackTrace); ok {
				stacktrace.FormatStackTraceDefault(to, stacker.StackTrace())
				fmt.Fprintf(to, "\n")
			} else if err, ok := r.(error); ok {
				fmt.Fprintf(to, "[错误对象没有栈信息] %s\n", godump.DumpStr(err))
				trace(to)
			} else {
				fmt.Fprintf(to, "[非错误对象] %s\n", godump.DumpStr(r))
				trace(to)
			}
			t.FailNow()
		} else {
			t.Output().Write(([]byte)("test ok"))
		}
		t.Output().Write(([]byte)("\n"))

		log.SetOutput(os.Stderr)
	}
}

var rememberedTestingAssetsDir string

func TestingAssetsDir() string {
	if rememberedTestingAssetsDir != "" {
		return rememberedTestingAssetsDir
	}

	if !testing.Testing() {
		panic("TestingAssetsDir仅用于go test测试")
	}

	me, _ := myenv.CurrentFileLine()

	rememberedTestingAssetsDir = filepath.Join(filepath.Dir(me), "../../assets")
	return rememberedTestingAssetsDir
}

func NoError(t testing.TB, err error) {
	if err == nil {
		return
	}

	if stacker, ok := err.(stacktrace.StackTrace); ok {
		stacktrace.FormatStackTraceDefault(ifaces_stream.ModernizeWriter(os.Stderr), stacker.StackTrace())
	} else {
		fmt.Fprintf(os.Stderr, "错误对象没有栈信息: %#v", err)
	}
	t.FailNow()
}

// Trace 打印调用栈信息，用于调试
func trace(to ifaces.ModernWriter) {
	// 打印调用栈
	pcs := make([]uintptr, 32)

	n := runtime.Callers(4, pcs)
	pcs = pcs[:n]

	frames := runtime.CallersFrames(pcs)
	for {
		frame, more := frames.Next()
		if frame.PC == 0 {
			return
		}
		fmt.Fprintf(to, "%s\n\t%s:%d\n", frame.Function, frame.File, frame.Line)

		if !more {
			return
		}
	}

}
