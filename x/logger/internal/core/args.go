package core

import (
	"github.com/jessevdk/go-flags"
)

// LoggerOptions 可用于组合"github.com/jessevdk/go-flags"参数
//
// 例如
//
//	type ProgramOptions struct {
//		Logger LoggerOptions `group:"输出选项"`
//	}
//	parser := flags.NewParser(&opts, flags.Default)
//
// 主要用于防止“未知参数”，Logger不一定需要实际使用这些参数
type LoggerOptions struct {
	Verbose   int    `long:"verbose" short:"v" description:"启用详细输出，重复启用TRACE级别" hidden:"1"`
	LogLevel  string `long:"log-level" description:"日志级别" choice:"trace" choice:"debug" choice:"info" choice:"warn" choice:"error" choice:"none" default:"info"`
	DebugTags string `env:"DEBUG" description:"调试标签筛选，多个标签用逗号分隔"`
}

func log_verbose_level(i int) Option {
	if i > 1 {
		return Console(LevelTrace)
	} else if i > 0 {
		return Console(LevelDebug)
	}
	return nil
}

func log_level(s string) []Option {
	var cfg []Option
	cfg = append(cfg, ConsoleEnabled(s != "none"))
	switch s {
	case "trace":
		cfg = append(cfg, Console(LevelTrace))
	case "debug":
		cfg = append(cfg, Console(LevelDebug))
	case "info":
		cfg = append(cfg, Console(LevelInfo))
	case "warn":
		cfg = append(cfg, Console(LevelWarn))
	case "error":
		cfg = append(cfg, Console(LevelError))
	case "none":
		// nothing
	default:
		Default().Warn("未知的日志级别，使用默认的info级别")
		cfg = append(cfg, Console(LevelInfo))
	}
	return cfg
}

// ApplyOptions 根据 [LoggerOptions] 配置日志系统
func ApplyOptions(opts *LoggerOptions) {
	var cfg []Option
	if opts.Verbose > 0 {
		cfg = append(cfg, log_verbose_level(opts.Verbose))
	}
	cfg = append(cfg, log_level(opts.LogLevel)...)
	Default().Set(cfg...)
	ApplyTags(opts.DebugTags)
}

type loggerOptions struct {
	Verbose   func()       `long:"verbose" short:"v" description:"启用详细输出，重复启用TRACE级别"`
	LogLevel  func(string) `long:"log-level" description:"日志级别" choice:"trace" choice:"debug" choice:"info" choice:"warn" choice:"error" choice:"none" default:"info"`
	DebugTags func(string) `env:"DEBUG" description:"调试标签筛选，多个标签用逗号分隔"`
}

func ApplyParser(parser *flags.Parser) {
	verboseLevel := 0

	o := loggerOptions{
		Verbose: func() {
			verboseLevel++
			if verboseLevel == 1 || verboseLevel == 2 {
				Default().Set(log_verbose_level(verboseLevel))
			}
		},
		LogLevel: func(s string) {
			vl := 0
			switch s {
			case "trace":
				vl = 2
			case "debug":
				vl = 1
			}

			if verboseLevel == 0 || vl > verboseLevel {
				Default().Set(log_level(s)...)
				verboseLevel = vl
			}
		},
		DebugTags: func(s string) {
			ApplyTags(s)
		},
	}
	parser.AddGroup("输出选项", "", &o)
}
