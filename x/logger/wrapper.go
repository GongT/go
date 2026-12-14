package logger

import (
	"context"
	"fmt"
	"log/slog"
)

// Set 更新包级默认日志实例的动态配置。
func Set(options ...Option) error {
	return Default().Set(options...)
}

// Close 关闭包级默认日志实例所属的运行时。
func Close() error {
	return Default().Close()
}

// Extend 基于包级默认日志实例创建子日志。
func Extend(tag string) *Logger {
	return Default().Extend(tag)
}

// Trace 向包级默认日志实例写入跟踪级别日志。
func Trace(message any, args ...any) {
	Default().logConvenience(context.Background(), LevelTrace, message, callerPC(3), args...)
}

// Debug 向包级默认日志实例写入调试级别日志。
func Debug(message any, args ...any) {
	Default().logConvenience(context.Background(), slog.LevelDebug, message, callerPC(3), args...)
}

// Info 向包级默认日志实例写入信息级别日志。
func Info(message any, args ...any) {
	Default().logConvenience(context.Background(), slog.LevelInfo, message, callerPC(3), args...)
}

// Warn 向包级默认日志实例写入警告级别日志。
func Warn(message any, args ...any) {
	Default().logConvenience(context.Background(), slog.LevelWarn, message, callerPC(3), args...)
}

// Error 向包级默认日志实例写入错误级别日志。
func Error(message any, args ...any) {
	Default().logConvenience(context.Background(), slog.LevelError, message, callerPC(3), args...)
}

// TraceContext 使用指定上下文写入跟踪级别日志。
func TraceContext(ctx context.Context, message any, args ...any) {
	Default().logConvenience(ctx, LevelTrace, message, callerPC(3), args...)
}

// DebugContext 使用指定上下文写入调试级别日志。
func DebugContext(ctx context.Context, message any, args ...any) {
	Default().logConvenience(ctx, slog.LevelDebug, message, callerPC(3), args...)
}

// InfoContext 使用指定上下文写入信息级别日志。
func InfoContext(ctx context.Context, message any, args ...any) {
	Default().logConvenience(ctx, slog.LevelInfo, message, callerPC(3), args...)
}

// WarnContext 使用指定上下文写入警告级别日志。
func WarnContext(ctx context.Context, message any, args ...any) {
	Default().logConvenience(ctx, slog.LevelWarn, message, callerPC(3), args...)
}

// ErrorContext 使用指定上下文写入错误级别日志。
func ErrorContext(ctx context.Context, message any, args ...any) {
	Default().logConvenience(ctx, slog.LevelError, message, callerPC(3), args...)
}

// LogE 按指定级别写入包级默认日志，并直接返回输出错误。
func LogE(ctx context.Context, level slog.Level, message any, args ...any) error {
	return Default().logE(ctx, level, message, callerPC(3), args...)
}

// Log 按指定级别写入包级默认日志；发生错误时可通过 LastError 查询。
func Log(ctx context.Context, level slog.Level, message any, args ...any) {
	Default().logConvenience(ctx, level, message, callerPC(3), args...)
}

// LogAttrs 使用 slog.Attr 列表写入包级默认日志，并直接返回输出错误。
func LogAttrs(ctx context.Context, level slog.Level, message any, attrs ...slog.Attr) error {
	return Default().logE(ctx, level, message, callerPC(3), attrsToArgs(attrs)...)
}

// Special 向包级默认日志实例写入原始特殊消息。
func Special(message SpecialMessage) error {
	return Default().special(message, callerPC(3))
}

// LastError 返回包级默认日志实例最近一次便捷日志调用的错误。
func LastError() error { return Default().LastError() }

// Deprecated: Trace(fmt.Sprintf(...))
func Tracef(message string, args ...any) {
	Default().logConvenience(context.Background(), LevelTrace, fmt.Sprintf(message, args...), callerPC(3))
}

// Deprecated: Debug(fmt.Sprintf(...))
func Debugf(message string, args ...any) {
	Default().logConvenience(context.Background(), slog.LevelDebug, fmt.Sprintf(message, args...), callerPC(3))
}

// Deprecated: Info(fmt.Sprintf(...))
func Infof(message string, args ...any) {
	Default().logConvenience(context.Background(), slog.LevelInfo, fmt.Sprintf(message, args...), callerPC(3))
}

// Deprecated: Error(fmt.Sprintf(...))
func Errorf(message string, args ...any) {
	Default().logConvenience(context.Background(), slog.LevelError, fmt.Sprintf(message, args...), callerPC(3))
}

// Deprecated: Fatal(fmt.Sprintf(...))
func Fatalf(message string, args ...any) {
	Default().logConvenience(context.Background(), slog.LevelError, fmt.Sprintf(message, args...), callerPC(3))
}

// Deprecated: Warn(fmt.Sprintf(...))
func Warnf(message string, args ...any) {
	Default().logConvenience(context.Background(), slog.LevelWarn, fmt.Sprintf(message, args...), callerPC(3))
}
