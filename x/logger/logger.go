// Package logger 提供基于 slog 的结构化日志、标签过滤和控制台协调功能。
package logger

import (
	"log/slog"

	"github.com/gongt/go/x/logger/internal/core"
	"github.com/jessevdk/go-flags"
)

// Logger 提供结构化日志、标签控制、控制台捕获和独占操作。
type Logger = core.Logger

// Option 配置日志初始化、创建或动态设置。
type Option = core.Option

// LoggerOptions 定义可由 go-flags 解析的日志选项。
type LoggerOptions = core.LoggerOptions

// SpecialMessage 提供原样输出到控制台的内容和可选的文件记录内容。
type SpecialMessage = core.SpecialMessage

// ClearScreen 表示清屏特殊消息，同时在日志文件中记录清屏事件。
type ClearScreen = core.ClearScreen

const (
	// LevelDebug 表示调试级别。
	LevelDebug = core.LevelDebug
	// LevelInfo 表示信息级别。
	LevelInfo = core.LevelInfo
	// LevelWarn 表示警告级别。
	LevelWarn = core.LevelWarn
	// LevelError 表示错误级别。
	LevelError = core.LevelError
	// LevelTrace 表示低于调试级别的跟踪级别。
	LevelTrace = core.LevelTrace
	// LevelSpecial 表示绕过普通级别过滤的特殊消息级别。
	LevelSpecial = core.LevelSpecial
)

var (
	// ErrNotInitialized 表示日志运行时未成功初始化。
	ErrNotInitialized = core.ErrNotInitialized
	// ErrAlreadyInit 表示日志已经初始化。
	ErrAlreadyInit = core.ErrAlreadyInit
	// ErrClosed 表示日志运行时正在关闭或已经关闭。
	ErrClosed = core.ErrClosed
	// ErrCaptureLimit 表示捕获缓冲已达到记录数上限。
	ErrCaptureLimit = core.ErrCaptureLimit
	// ErrNotOwner 表示当前实例不持有控制台独占权。
	ErrNotOwner = core.ErrNotOwner
	// ErrCaptureConflict 表示捕获范围与已有捕获或控制台独占范围冲突。
	ErrCaptureConflict = core.ErrCaptureConflict
	// AlternateBuffer 是备用屏幕状态管理器，默认未初始化。
	AlternateBuffer = core.AlternateBuffer
)

// Init 初始化默认日志并将其设置为 slog 默认日志；重复初始化返回 ErrAlreadyInit。
func Init(options ...Option) error { return core.Init(options...) }

// Default 返回默认日志；首次调用时若尚未初始化，则按默认配置懒初始化。
// 懒初始化不会设置 slog 默认日志，初始化错误可通过返回实例的 LastError 查询。
func Default() *Logger { return core.Default() }

// Create 在当前运行目录中创建独立日志文件，级别默认继承自默认日志。
// Store 必须指定运行目录内的相对文件路径；实例共享运行时和资源生命周期。
func Create(options ...Option) (*Logger, error) {
	return core.Create(options...)
}

// ConsoleEnabled 设置实例是否启用控制台输出。
func ConsoleEnabled(enabled bool) Option { return core.ConsoleEnabled(enabled) }

// Store 设置日志存储路径；主日志路径无扩展名时按目录处理。
func Store(path string) Option { return core.Store(path) }

// Tag 设置日志实例的标签。
func Tag(tag string) Option { return core.Tag(tag) }

// Console 设置控制台输出的最低级别。
func Console(level slog.Leveler) Option { return core.Console(level) }

// File 设置日志文件输出的最低级别。
func File(level slog.Leveler) Option { return core.File(level) }

// InheritConsole 清除自身的控制台级别设置，重新继承父级或全局级别。
func InheritConsole() Option { return core.InheritConsole() }

// InheritFile 清除自身的文件级别设置，重新继承父级或全局级别。
func InheritFile() Option { return core.InheritFile() }

// Retain 设置保留的旧运行目录数量，不包括本次运行目录。
func Retain(count int) Option { return core.Retain(count) }

// DisableConsole 禁用实例的控制台输出。
func DisableConsole() Option { return core.DisableConsole() }

// ApplyTags 替换进程级 DEBUG 标签规则；规则无效时保留原设置。
func ApplyTags(value string) error { return core.ApplyTags(value) }

// AppliedTags 返回当前生效的逗号分隔标签规则。
func AppliedTags() string { return core.AppliedTags() }

// IsEnabled 按当前进程级 DEBUG 规则检查指定标签。
func IsEnabled(tag string) bool { return core.IsEnabled(tag) }

// ApplyOptions 将解析后的日志选项应用于默认日志和标签规则。
func ApplyOptions(opts *LoggerOptions) {
	core.ApplyOptions(opts)
}

// ApplyParser 向解析器注册日志级别和标签选项。
func ApplyParser(parser *flags.Parser) { core.ApplyParser(parser) }
