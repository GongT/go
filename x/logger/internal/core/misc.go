package core

import (
	"log/slog"
	"runtime"
	"time"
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
