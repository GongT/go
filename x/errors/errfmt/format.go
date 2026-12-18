package errfmt

import (
	"fmt"
	"strings"

	"github.com/goforj/godump"
	stacktrace "github.com/gongt/go/internal/std/stacktrace"
	CSI "github.com/gongt/go/internal/string/csi"
	"github.com/gongt/go/internal/string/sbuild"
	"github.com/gongt/go/x/errors"
	"github.com/gongt/go/x/errors/internal/helpers"
	"github.com/gongt/go/x/errors/internal/readers"
	"github.com/gongt/go/x/ifaces"
)

func FormatErrorString(e any, color bool) string {
	sb := strings.Builder{}
	FormatErrorTo(&sb, e, color)
	return sb.String()
}

func FormatErrorTo(sb ifaces.ModernWriter, e any, color bool) {
	sbc := sbuild.NewColor(sb, color)
	switch err := e.(type) {
	case *panicBox:
		formatError(sbc, err.Unwrap())
	case error:
		formatError(sbc, err)
	default:
		formatError(sbc, fmt.Errorf("FormatError输入了非error的类型: %v", err))
	}
}

func formatError(sb sbuild.ColorBuilder, err error) {
	c := CSI.Swap | CSI.Fore | CSI.Red
	defer sb.Padding("%s %s", c, c.ToReset())()
	var level uint
	formatErrorOne(sb, err, level)
	level++
	for err := range helpers.IterReasonChain(err) {
		formatErrorOne(sb, err, level)
		level++
	}
}

func check_join(sb sbuild.ColorBuilder, err error) {
	if _, ok := err.(readers.Separatable); ok {
		sb.Write("%s<合并错误>%s ", CSI.Dim, CSI.Dim.ToReset())
	}
}

func findDetailer(err error) (detailer, bool) {
	for {
		if d, ok := err.(detailer); ok {
			return d, true
		}
		if u, ok := err.(readers.Unwrapable); ok {
			err = u.Unwrap()
			continue
		}
		return nil, false
	}
}

func formatErrorOne(sb sbuild.ColorBuilder, err error, level uint) {
	if level == 0 {
		c := CSI.Swap | CSI.Fore | CSI.Red
		sb.Write("%s 错误 %s ", c|CSI.Bold, c.ToReset())

		check_join(sb, err)

		sb.WriteLine("%s%s", err.Error(), CSI.Bold.ToReset())

		if _, ok := findDetailer(err); ok {
			formatDetails(sb, err, level) // details 会遍历整个树，所以只需要在开头输出一次
		} else {
			c := CSI.Fore | CSI.Gray
			godump.Dump(err)
			sb.Write(" %s无附加数据%s\n", c, c.ToReset())
		}
	} else {
		c := CSI.Swap | CSI.Fore | CSI.Yellow | CSI.Bold
		sb.Write("%s 以上错误发生于处理另一个错误时 %s ", c, c.ToReset())

		check_join(sb, err)

		// r := sb.Padding("%s %s ", c, c.ToReset())
		sb.WriteRawLine(err.Error())
		// r()
	}

	if strace := errors.With(err).FindStackTrace().StackTrace(); len(strace) > 0 {
		stacktrace.FormatStackColor(sb, strace)
	} else {
		st := stacktrace.CaptureStackTrace(2, 0) // ... | FormatError | formatErrorOne

		if stacktrace.DetectPanicPath(st) {
			sb.WriteLine("  ! %s检测到panic路径%s", CSI.Fore|CSI.Yellow, CSI.Fore.ToReset())
		} else {
			sb.WriteLine("  - %s缺少栈信息%s", CSI.Fore|CSI.Yellow, CSI.Fore.ToReset())
		}
		stacktrace.FormatStackColor(sb, st)
	}
	sb.NewLine()
}

type detailer interface {
	Details() map[string]any
}

func formatDetails(sb sbuild.ColorBuilder, err error, _ uint) {
	details := make(map[string]any)
	for detail := range helpers.IterEveryDetail(err) {
		for k, v := range detail {
			if k == "reason" { // reason字段是原因链
				continue
			}
			if _, exists := details[k]; !exists {
				details[k] = v
			}
		}
	}

	if len(details) == 0 {
		return
	}

	sb.WriteLine("» %s附加数据%s", CSI.Fore|CSI.Blue, CSI.Fore.ToReset())
	for k, v := range details {
		sb.WriteLine(" ◈ %s: %s%v%s", k, CSI.Dim, v, CSI.Dim.ToReset())
	}

}
