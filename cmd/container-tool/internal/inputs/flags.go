package inputs

import (
	"fmt"
	"os"

	"github.com/gongt/go/pkg/errors"
	"github.com/gongt/go/pkg/signals"
	"github.com/jessevdk/go-flags"
)

// ParseFlags 解析命令行标志并返回第一个位置参数作为命令
func ParseFlags[T any](options T) (T, *flags.Command) {
	parser := flags.NewParser(options, flags.Default|flags.AllowBoolValues)
	parser.SubcommandsOptional = false

	parser.UnknownOptionHandler = func(option string, arg flags.SplitArgument, args []string) ([]string, error) {
		fmt.Fprintf(os.Stderr, "未知选项: %s\n", option)
		signals.AppQuit.Abort()
		return nil, nil
	}

	ex, e := parser.Parse()
	if e != nil {
		if flagsErr, ok := errors.AsType[*flags.Error](e); ok {
			if flagsErr.Type == flags.ErrHelp {
				signals.AppQuit.MainFinish()
			} else {
				signals.AppQuit.Abort()
			}
		}
		signals.AppQuit.Fatal(e)
	}

	if len(ex) > 0 {
		fmt.Fprintf(os.Stderr, "多余参数: %s\n", ex[0])
		signals.AppQuit.Abort()
	}

	if parser.Active == nil {
		parser.WriteHelp(os.Stderr)
		fmt.Fprintln(os.Stderr, "缺少命令")
		signals.AppQuit.Abort()
	}

	return options, parser.Active
}
