package logger

import (
	"context"
	"fmt"
	"log/slog"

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

// Trace 向默认日志写入跟踪级别消息。
func Trace(message any, args ...any) {
	core.LogAt(context.Background(), LevelTrace, message, core.CallerPC(), args...)
}

// Debug 向默认日志写入调试级别消息。
func Debug(message any, args ...any) {
	core.LogAt(context.Background(), LevelDebug, message, core.CallerPC(), args...)
}

// Info 向默认日志写入信息级别消息。
func Info(message any, args ...any) {
	core.LogAt(context.Background(), LevelInfo, message, core.CallerPC(), args...)
}

// Warn 向默认日志写入警告级别消息。
func Warn(message any, args ...any) {
	core.LogAt(context.Background(), LevelWarn, message, core.CallerPC(), args...)
}

// Error 向默认日志写入错误级别消息。
func Error(message any, args ...any) {
	core.LogAt(context.Background(), LevelError, message, core.CallerPC(), args...)
}

// TraceContext 使用指定上下文向默认日志写入跟踪级别消息。
func TraceContext(ctx context.Context, message any, args ...any) {
	core.LogAt(ctx, LevelTrace, message, core.CallerPC(), args...)
}

// DebugContext 使用指定上下文向默认日志写入调试级别消息。
func DebugContext(ctx context.Context, message any, args ...any) {
	core.LogAt(ctx, LevelDebug, message, core.CallerPC(), args...)
}

// InfoContext 使用指定上下文向默认日志写入信息级别消息。
func InfoContext(ctx context.Context, message any, args ...any) {
	core.LogAt(ctx, LevelInfo, message, core.CallerPC(), args...)
}

// WarnContext 使用指定上下文向默认日志写入警告级别消息。
func WarnContext(ctx context.Context, message any, args ...any) {
	core.LogAt(ctx, LevelWarn, message, core.CallerPC(), args...)
}

// ErrorContext 使用指定上下文向默认日志写入错误级别消息。
func ErrorContext(ctx context.Context, message any, args ...any) {
	core.LogAt(ctx, LevelError, message, core.CallerPC(), args...)
}

// LogE 按指定级别向默认日志写入消息和属性，并返回格式化或输出错误。
func LogE(ctx context.Context, level slog.Level, message any, args ...any) error {
	return core.LogAtE(ctx, level, message, core.CallerPC(), args...)
}

// Log 按指定级别向默认日志写入消息和属性；需要处理错误时可使用 [LogE]。
func Log(ctx context.Context, level slog.Level, message any, args ...any) {
	core.LogAt(ctx, level, message, core.CallerPC(), args...)
}

// LogAttrs 按指定级别向默认日志写入消息和属性列表，并返回格式化或输出错误。
func LogAttrs(ctx context.Context, level slog.Level, message any, attrs ...slog.Attr) error {
	return core.LogAttrsAt(ctx, level, message, core.CallerPC(), attrs...)
}

// Special 向默认日志写入特殊消息；消息绕过普通级别过滤，但仍受标签规则控制。
func Special(message SpecialMessage) error { return core.SpecialAt(message, core.CallerPC()) }

// Tracef 格式化消息并以跟踪级别写入默认日志。
//
// Deprecated: 请使用 Trace(fmt.Sprintf(...))。
func Tracef(message string, args ...any) {
	core.LogAt(context.Background(), LevelTrace, fmt.Sprintf(message, args...), core.CallerPC())
}

// Debugf 格式化消息并以调试级别写入默认日志。
//
// Deprecated: 请使用 Debug(fmt.Sprintf(...))。
func Debugf(message string, args ...any) {
	core.LogAt(context.Background(), LevelDebug, fmt.Sprintf(message, args...), core.CallerPC())
}

// Infof 格式化消息并以信息级别写入默认日志。
//
// Deprecated: 请使用 Info(fmt.Sprintf(...))。
func Infof(message string, args ...any) {
	core.LogAt(context.Background(), LevelInfo, fmt.Sprintf(message, args...), core.CallerPC())
}

// Warnf 格式化消息并以警告级别写入默认日志。
//
// Deprecated: 请使用 Warn(fmt.Sprintf(...))。
func Warnf(message string, args ...any) {
	core.LogAt(context.Background(), LevelWarn, fmt.Sprintf(message, args...), core.CallerPC())
}

// Errorf 格式化消息并以错误级别写入默认日志。
//
// Deprecated: 请使用 Error(fmt.Sprintf(...))。
func Errorf(message string, args ...any) {
	core.LogAt(context.Background(), LevelError, fmt.Sprintf(message, args...), core.CallerPC())
}

// Fatalf 格式化消息并以错误级别写入默认日志，程序继续执行。
//
// Deprecated: 请使用 Error(fmt.Sprintf(...))。
func Fatalf(message string, args ...any) {
	core.LogAt(context.Background(), LevelError, fmt.Sprintf(message, args...), core.CallerPC())
}
