package core

import (
	"fmt"
	"log/slog"
	"runtime"
	"time"

	"github.com/gongt/go/internal/errors"
	"github.com/gongt/go/internal/string/colors"
	"github.com/gongt/go/x/system/terminal"
)

// SpecialMessage 提供控制台原始内容和可选的特殊 JSON 文件内容。
type SpecialMessage interface {
	// JsonFile 返回可选的 JSON 内容；非空时写入所属日志文件。
	JsonFile() string

	// Console 返回原样写入控制台的内容。
	Console() string
}

func CallerPC() uintptr {
	var pcs [1]uintptr
	// 跳过 runtime.Callers、CallerPC 和直接调用者。
	if runtime.Callers(3, pcs[:]) == 0 {
		return 0
	}
	return pcs[0]
}

func runtimeNow() time.Time {
	return time.Now()
}

func terminalColorEnabled() bool {
	return !terminal.NO_COLOR
}

func attrsToArgs(attrs []slog.Attr) []any {
	args := make([]any, 0, len(attrs))
	for _, attr := range attrs {
		args = append(args, attr)
	}
	return args
}

func slogArgsToAttrs(args []any) []slog.Attr {
	var record slog.Record
	record.Add(args...)
	attrs := make([]slog.Attr, 0, record.NumAttrs())
	record.Attrs(func(attr slog.Attr) bool {
		attrs = append(attrs, attr)
		return true
	})
	return attrs
}

func normalizeMessage(message any, color bool) (string, string, []any, error) {
	switch value := message.(type) {
	case colors.FormatterRecord:
		params := append([]any(nil), value.Params()...)
		consoleParams := make([]any, len(params))
		fileParams := make([]any, len(params))
		for i, param := range params {
			if colored, ok := param.(colors.ColorString); ok {
				fileParams[i] = colored.Monochrome()
				if color {
					consoleParams[i] = colored.Colorful()
				} else {
					consoleParams[i] = colored.Monochrome()
				}
				continue
			}
			fileParams[i] = param
			consoleParams[i] = param
		}
		return value.Format(), fmt.Sprintf(value.Format(), consoleParams...), fileParams,
			nil
	case colors.ColorString:
		console := value.Monochrome()
		if color {
			console = value.Colorful()
		}
		return value.Monochrome(), console, nil, nil
	case string:
		return value, value, nil, nil
	case fmt.Stringer:
		text := value.String()
		return text, text, nil, nil
	default:
		return "", "", nil, errors.NewAnonymous("不支持的日志消息类型：%T", message)
	}
}
