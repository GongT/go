package stacktrace

import (
	"fmt"
	"sync/atomic"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/internal/string/sbuild"
	"github.com/gongt/go/x/ifaces"
)

type formatFunc = func(sb ifaces.ModernWriter, stackInfo StackTraceArray, isTerminal bool)

var callbackStore = atomic.Pointer[formatFunc]{}

func init() {
	r := colorFormat
	if myenv.NO_COLOR {
		r = monoFormat
	}
	callbackStore.CompareAndSwap(nil, &r)
}

func SetStackTraceFormater(f formatFunc) {
	callbackStore.Store(&f)
}

func FormatStackTrace(sb ifaces.ModernWriter, stackInfo StackTraceArray, isTerminal bool) {
	(*callbackStore.Load())(sb, stackInfo, isTerminal)
}

func FormatStackTraceDefault(sb ifaces.ModernWriter, stackInfo StackTraceArray) {
	FormatStackTrace(sb, stackInfo, !myenv.NO_COLOR)
}

func monoFormat(sb ifaces.ModernWriter, stackInfo StackTraceArray, isTerminal bool) {
	for frame := range IterateStack(stackInfo) {
		sb.WriteByte('\n')
		sb.WriteString(fmt.Sprintf("%#v", frame))
	}
}

func colorFormat(sb ifaces.ModernWriter, stackInfo StackTraceArray, isTerminal bool) {
	csb := sbuild.NewColor(sb, isTerminal)
	FormatStackColor(csb, stackInfo)
}
