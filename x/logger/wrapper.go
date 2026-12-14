package logger

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"

	"github.com/gongt/go/x/logger/internal/core"
)

// Set 动态更新默认日志的级别或控制台启用状态。
func Set(options ...Option) error {
	logger, err := core.DefaultE()
	if err != nil {
		return err
	}
	return logger.Set(options...)
}

// Close 关闭默认日志所属的共享运行时及其所有日志文件。
func Close() error {
	logger, err := core.DefaultE()
	if err != nil {
		return err
	}
	return logger.Close()
}

// Extend 基于默认日志创建子日志，继承其文件、级别和标签状态。
func Extend(tag string) *Logger { return Default().Extend(tag) }

func callerPC(more int) uintptr {
	var pcs [1]uintptr
	// 3 = 跳过 runtime.Callers、callerPC 和调用者本身
	if runtime.Callers(3+more, pcs[:]) == 0 {
		return 0
	}
	return pcs[0]
}

// Trace 向默认日志写入跟踪级别消息。
func Trace(message any, args ...any) {
	core.LogAt(context.Background(), LevelTrace, message, callerPC(0), args...)
}

// Debug 向默认日志写入调试级别消息。
func Debug(message any, args ...any) {
	core.LogAt(context.Background(), LevelDebug, message, callerPC(0), args...)
}

// Info 向默认日志写入信息级别消息。
func Info(message any, args ...any) {
	core.LogAt(context.Background(), LevelInfo, message, callerPC(0), args...)
}

// Warn 向默认日志写入警告级别消息。
func Warn(message any, args ...any) {
	core.LogAt(context.Background(), LevelWarn, message, callerPC(0), args...)
}

// Error 向默认日志写入错误级别消息。
func Error(message any, args ...any) {
	core.LogAt(context.Background(), LevelError, message, callerPC(0), args...)
}

// TraceContext 使用指定上下文向默认日志写入跟踪级别消息。
func TraceContext(ctx context.Context, message any, args ...any) {
	core.LogAt(ctx, LevelTrace, message, callerPC(0), args...)
}

// DebugContext 使用指定上下文向默认日志写入调试级别消息。
func DebugContext(ctx context.Context, message any, args ...any) {
	core.LogAt(ctx, LevelDebug, message, callerPC(0), args...)
}

// InfoContext 使用指定上下文向默认日志写入信息级别消息。
func InfoContext(ctx context.Context, message any, args ...any) {
	core.LogAt(ctx, LevelInfo, message, callerPC(0), args...)
}

// WarnContext 使用指定上下文向默认日志写入警告级别消息。
func WarnContext(ctx context.Context, message any, args ...any) {
	core.LogAt(ctx, LevelWarn, message, callerPC(0), args...)
}

// ErrorContext 使用指定上下文向默认日志写入错误级别消息。
func ErrorContext(ctx context.Context, message any, args ...any) {
	core.LogAt(ctx, LevelError, message, callerPC(0), args...)
}

// LogE 按指定级别向默认日志写入消息和属性，并返回格式化或输出错误。
func LogE(ctx context.Context, level slog.Level, message any, args ...any) error {
	return core.LogAtE(ctx, level, message, callerPC(0), args...)
}

// Log 按指定级别向默认日志写入消息和属性；需要处理错误时可使用 [LogE]。
func Log(ctx context.Context, level slog.Level, message any, args ...any) {
	core.LogAt(ctx, level, message, callerPC(0), args...)
}

// LogAttrs 按指定级别向默认日志写入消息和属性列表，并返回格式化或输出错误。
func LogAttrs(ctx context.Context, level slog.Level, message any, attrs ...slog.Attr) error {
	return core.LogAttrsAt(ctx, level, message, callerPC(0), attrs...)
}

// Special 向默认日志写入特殊消息；消息绕过普通级别过滤，但仍受标签规则控制。
func Special(message SpecialMessage) error { return core.SpecialAt(message, callerPC(0)) }

// Tracef 格式化消息并以跟踪级别写入默认日志。
//
// Deprecated: 请使用 Trace(fmt.Sprintf(...))。
func Tracef(message string, args ...any) {
	core.LogAt(context.Background(), LevelTrace, fmt.Sprintf(message, args...), callerPC(0))
}

// Debugf 格式化消息并以调试级别写入默认日志。
//
// Deprecated: 请使用 Debug(fmt.Sprintf(...))。
func Debugf(message string, args ...any) {
	core.LogAt(context.Background(), LevelDebug, fmt.Sprintf(message, args...), callerPC(0))
}

// Infof 格式化消息并以信息级别写入默认日志。
//
// Deprecated: 请使用 Info(fmt.Sprintf(...))。
func Infof(message string, args ...any) {
	core.LogAt(context.Background(), LevelInfo, fmt.Sprintf(message, args...), callerPC(0))
}

// Warnf 格式化消息并以警告级别写入默认日志。
//
// Deprecated: 请使用 Warn(fmt.Sprintf(...))。
func Warnf(message string, args ...any) {
	core.LogAt(context.Background(), LevelWarn, fmt.Sprintf(message, args...), callerPC(0))
}

// Errorf 格式化消息并以错误级别写入默认日志。
//
// Deprecated: 请使用 Error(fmt.Sprintf(...))。
func Errorf(message string, args ...any) {
	core.LogAt(context.Background(), LevelError, fmt.Sprintf(message, args...), callerPC(0))
}

// Fatalf 格式化消息并以错误级别写入默认日志，程序继续执行。
//
// Deprecated: 请使用 Error(fmt.Sprintf(...))。
func Fatalf(message string, args ...any) {
	core.LogAt(context.Background(), LevelError, fmt.Sprintf(message, args...), callerPC(0))
}
