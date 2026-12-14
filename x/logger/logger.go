// Package logger 提供基于 slog 的结构化日志、标签过滤和控制台协调功能。
package logger

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"log/slog"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/gongt/go/x/errors"
	"github.com/gongt/go/x/lifecycle/app/quit"
)

const (
	LevelDebug slog.Level = slog.LevelDebug
	LevelInfo  slog.Level = slog.LevelInfo
	LevelWarn  slog.Level = slog.LevelWarn
	LevelError slog.Level = slog.LevelError

	// LevelTrace 是低于 slog.LevelDebug 的跟踪级别。
	LevelTrace slog.Level = slog.LevelDebug - 4
	// LevelSpecial 是绕过普通级别过滤的特殊级别。
	LevelSpecial      slog.Level = slog.Level(1<<31 - 1)
	maxCaptureRecords            = 1000
)

var (
	// ErrNotInitialized 表示日志运行时尚未成功初始化。
	ErrNotInitialized = stderrors.New("日志尚未初始化")
	// ErrAlreadyInit 表示日志运行时已经初始化。
	ErrAlreadyInit = stderrors.New("日志已初始化")
	// ErrClosed 表示日志运行时正在关闭或已经关闭。
	ErrClosed = stderrors.New("日志运行时已关闭")
	// ErrCaptureLimit 表示捕获缓冲已达到每节点的记录数上限。
	ErrCaptureLimit = stderrors.New("捕获日志已达到1000条上限")
	// ErrNotOwner 表示当前实例没有控制台独占权。
	ErrNotOwner = stderrors.New("当前日志实例不持有控制台独占权")
	// ErrCaptureConflict 表示捕获范围与控制台独占范围发生冲突。
	ErrCaptureConflict = stderrors.New("控制台独占与日志捕获范围冲突")
)

// Logger 提供结构化日志、标签控制、控制台捕获和独占操作。
type Logger struct {
	node           *loggerNode
	runtime        *runtimeState
	file           *trackedFile
	handler        slog.Handler
	consoleEnabled *atomic.Bool
	lastMu         sync.Mutex
	lastErr        error
}

// loggerNode 保存日志实例的身份、标签继承关系和标签覆盖状态。
type loggerNode struct {
	id           uint64
	parent       *loggerNode
	levelParent  *loggerNode
	tag          string
	runtime      *runtimeState
	override     atomic.Int32
	consoleLevel atomic.Pointer[slog.Level]
	fileLevel    atomic.Pointer[slog.Level]
}

const (
	tagDefault int32 = iota
	tagEnabled
	tagDisabled
)

var nextNodeID atomic.Uint64

var global struct {
	sync.Mutex
	initialized bool
	logger      *Logger
	runtime     *runtimeState
}

// Init 初始化包级默认日志实例；同一进程重复初始化会返回 ErrAlreadyInit。
func Init(options ...Option) error {
	global.Lock()
	defer global.Unlock()
	if global.initialized {
		return ErrAlreadyInit
	}
	if err := loadEnvironmentTags(); err != nil {
		return err
	}
	cfg := defaultConfig()
	for _, option := range options {
		if option == nil {
			return errors.NewAnonymous("日志配置项不能为空")
		}
		if err := option(&cfg); err != nil {
			return err
		}
	}
	rt, err := newRuntime(cfg)
	if err != nil {
		return err
	}

	quit.Register(global.logger)

	if err := publishRunDir(rt); err != nil {
		return stderrors.Join(err, rt.close())
	}
	global.runtime = rt
	global.logger = newLogger(rt, nil, cfg.tag, nil)
	global.logger.node.setLevels(cfg)
	global.initialized = true
	global.logger.EnableTag() // 默认情况下，包级日志忽略 DEBUG 强制启用
	global.logger.Debug(fmt.Sprintf("日志创建成功 | %s", rt.mainFile.path))
	return nil
}

// Default 返回包级默认日志实例；首次调用时会按默认配置懒初始化。
func Default() *Logger {
	global.Lock()
	defer global.Unlock()
	if !global.initialized {
		cfg := defaultConfig()
		rt, err := newRuntime(cfg)
		if err != nil {
			logger := newLogger(nil, nil, "", nil)
			logger.setError(err)
			return logger
		}
		if err := publishRunDir(rt); err != nil {
			logger := newLogger(nil, nil, "", nil)
			logger.setError(stderrors.Join(err, rt.close()))
			return logger
		}
		global.runtime = rt
		global.logger = newLogger(rt, nil, cfg.tag, nil)
		global.initialized = true
		global.logger.EnableTag() // 默认情况下，包级日志忽略 DEBUG 强制启用
		global.logger.Debug(fmt.Sprintf("日志创建成功 | %s", rt.mainFile.path))
	}
	return global.logger
}

// Create 创建与默认实例相互独立的日志实例，并在当前运行目录中打开子日志文件。
func Create(options ...Option) (*Logger, error) {
	base := Default()
	if base.runtime == nil {
		return nil, base.LastError()
	}
	if base.runtime.isClosingOrClosed() {
		return nil, ErrClosed
	}
	cfg := defaultConfig()
	cfg.store = ""
	for _, option := range options {
		if option == nil {
			return nil, errors.NewAnonymous("日志配置项不能为空")
		}
		if err := option(&cfg); err != nil {
			return nil, err
		}
	}
	if cfg.retention != defaultConfig().retention {
		return nil, errors.NewAnonymous("子日志不能更改运行目录保留策略")
	}
	file, err := base.runtime.openChild(cfg.store)
	if err != nil {
		return nil, err
	}
	consoleEnabled := new(atomic.Bool)
	consoleEnabled.Store(cfg.consoleEnable)
	logger := newLoggerConfigured(base.runtime, nil, base.node, cfg.tag, file, consoleEnabled, nil)
	logger.node.setLevels(cfg)

	global.logger.Trace(fmt.Sprintf("日志创建成功 | %s", file.path)) // 所有日志创建都在主日志中记录
	return logger, nil
}

func newLogger(rt *runtimeState, parent *loggerNode, tag string, handler slog.Handler) *Logger {
	if rt == nil {
		return newLoggerConfigured(nil, parent, parent, tag, nil, nil, handler)
	}
	return newLoggerConfigured(rt, parent, parent, tag, rt.mainFile, &rt.consoleEnabled, handler)
}

func newLoggerConfigured(rt *runtimeState, parent, levelParent *loggerNode, tag string, file *trackedFile, consoleEnabled *atomic.Bool, handler slog.Handler) *Logger {
	node := &loggerNode{id: nextNodeID.Add(1), parent: parent, levelParent: levelParent, tag: tag, runtime: rt}
	fullTag := tag
	if parent != nil && parent.tag != "" && tag != "" {
		fullTag = parent.tag + ":" + tag
	} else if parent != nil && parent.tag != "" {
		fullTag = parent.tag
	}
	node.tag = fullTag
	if handler == nil && rt != nil {
		handler = rt.newHandler(node, file, consoleEnabled)
	}
	return &Logger{
		node:           node,
		runtime:        rt,
		file:           file,
		handler:        handler,
		consoleEnabled: consoleEnabled,
	}
}

// Extend 创建当前实例的子日志；子日志继承文件、级别配置和标签状态祖先关系。
func (l *Logger) Extend(tag string) *Logger {
	if l == nil {
		return nil
	}
	return newLoggerConfigured(l.runtime, l.node, l.node, tag, l.file, l.consoleEnabled, nil)
}

// With 返回附加结构化属性的新日志对象，不修改当前对象。
func (l *Logger) With(args ...any) *Logger {
	if l == nil {
		return nil
	}
	clone := &Logger{
		node: l.node, runtime: l.runtime, file: l.file,
		consoleEnabled: l.consoleEnabled,
	}
	if l.handler != nil {
		clone.handler = l.handler.WithAttrs(slogArgsToAttrs(args))
	}
	return clone
}

// WithGroup 返回将后续属性放入指定组的新日志对象。
func (l *Logger) WithGroup(name string) *Logger {
	if l == nil {
		return nil
	}
	clone := &Logger{
		node: l.node, runtime: l.runtime, file: l.file,
		consoleEnabled: l.consoleEnabled,
	}
	if l.handler != nil {
		clone.handler = l.handler.WithGroup(name)
	}
	return clone
}

// EnableTag 显式启用当前实例及其后代的控制台输出。
func (l *Logger) EnableTag() {
	l.node.override.Store(tagEnabled)
}

// DisableTag 显式禁用当前实例及其后代的控制台输出。
func (l *Logger) DisableTag() {
	l.node.override.Store(tagDisabled)
}

// UseDefaultTag 清除当前实例的手动输出覆盖，使其重新跟随全局 DEBUG 规则。
func (l *Logger) UseDefaultTag() {
	l.node.override.Store(tagDefault)
}

// Enabled 报告指定级别是否会写入任一启用的输出目标。
func (l *Logger) Enabled(ctx context.Context, level slog.Level) bool {
	if l == nil || l.handler == nil {
		return false
	}
	return l.handler.Enabled(ctx, level)
}

// LastError 返回最近一次便捷日志调用遇到的写入错误，不会清除该错误。
func (l *Logger) LastError() error {
	if l == nil {
		return nil
	}
	l.lastMu.Lock()
	defer l.lastMu.Unlock()
	return l.lastErr
}

func (l *Logger) setError(err error) {
	if l == nil || err == nil {
		return
	}
	l.lastMu.Lock()
	l.lastErr = err
	l.lastMu.Unlock()
}

// LogE 按指定级别写入日志，并直接返回格式化或输出错误。
func (l *Logger) LogE(ctx context.Context, level slog.Level, message any, args ...any) error {
	return l.logE(ctx, level, message, callerPC(3), args...)
}

func (l *Logger) logE(ctx context.Context, level slog.Level, message any, pc uintptr, args ...any) error {
	if l == nil || l.handler == nil {
		if l != nil {
			if err := l.LastError(); err != nil {
				return err
			}
		}
		return ErrNotInitialized
	}
	if !l.handler.Enabled(ctx, level) {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	msg, colorMsg, params, err := normalizeMessage(message, terminalColorEnabled())
	if err != nil {
		return err
	}
	record := slog.NewRecord(runtimeNow(), level, msg, pc)
	if colorMsg != msg || params != nil {
		record.AddAttrs(slog.Any(internalMessageKey, messageData{console: colorMsg, params: params}))
	}
	record.Add(args...)
	err = l.handler.Handle(ctx, record)
	if err != nil {
		return errors.Extend(err, "写入日志失败")
	}
	return nil
}

// Log 按指定级别写入日志；发生错误时可通过 LastError 查询。
func (l *Logger) Log(ctx context.Context, level slog.Level, message any, args ...any) {
	l.logConvenience(ctx, level, message, callerPC(3), args...)
}

func (l *Logger) logConvenience(ctx context.Context, level slog.Level, message any, pc uintptr, args ...any) {
	if err := l.logE(ctx, level, message, pc, args...); err != nil {
		l.setError(err)
	}
}

// Trace 写入跟踪级别日志。
func (l *Logger) Trace(message any, args ...any) {
	l.logConvenience(context.Background(), LevelTrace, message, callerPC(3), args...)
}

// Debug 写入调试级别日志。
func (l *Logger) Debug(message any, args ...any) {
	l.logConvenience(context.Background(), slog.LevelDebug, message, callerPC(3), args...)
}

// Info 写入信息级别日志。
func (l *Logger) Info(message any, args ...any) {
	l.logConvenience(context.Background(), slog.LevelInfo, message, callerPC(3), args...)
}

// Warn 写入警告级别日志。
func (l *Logger) Warn(message any, args ...any) {
	l.logConvenience(context.Background(), slog.LevelWarn, message, callerPC(3), args...)
}

// Error 写入错误级别日志。
func (l *Logger) Error(message any, args ...any) {
	l.logConvenience(context.Background(), slog.LevelError, message, callerPC(3), args...)
}

// TraceContext 使用指定上下文写入跟踪级别日志。
func (l *Logger) TraceContext(ctx context.Context, message any, args ...any) {
	l.logConvenience(ctx, LevelTrace, message, callerPC(3), args...)
}

// DebugContext 使用指定上下文写入调试级别日志。
func (l *Logger) DebugContext(ctx context.Context, message any, args ...any) {
	l.logConvenience(ctx, slog.LevelDebug, message, callerPC(3), args...)
}

// InfoContext 使用指定上下文写入信息级别日志。
func (l *Logger) InfoContext(ctx context.Context, message any, args ...any) {
	l.logConvenience(ctx, slog.LevelInfo, message, callerPC(3), args...)
}

// WarnContext 使用指定上下文写入警告级别日志。
func (l *Logger) WarnContext(ctx context.Context, message any, args ...any) {
	l.logConvenience(ctx, slog.LevelWarn, message, callerPC(3), args...)
}

// ErrorContext 使用指定上下文写入错误级别日志。
func (l *Logger) ErrorContext(ctx context.Context, message any, args ...any) {
	l.logConvenience(ctx, slog.LevelError, message, callerPC(3), args...)
}

// Special 写入绕过级别过滤的原始特殊消息；消息仍受标签规则控制。
func (l *Logger) Special(message SpecialMessage) error {
	return l.special(message, callerPC(3))
}

func (l *Logger) special(message SpecialMessage, pc uintptr) error {
	if l == nil || l.node == nil {
		return ErrNotInitialized
	}
	if l.runtime != nil && l.runtime.isClosingOrClosed() {
		return ErrClosed
	}
	if l.runtime == nil {
		if err := l.LastError(); err != nil {
			return err
		}
		return ErrNotInitialized
	}
	if message == nil {
		return errors.NewAnonymous("Special消息不能为空")
	}
	if !tagEnabledFor(l.node) {
		return nil
	}
	var result error
	if raw := message.JsonFile(); raw != "" {
		var payload any = raw
		if json.Valid([]byte(raw)) {
			payload = json.RawMessage(raw)
		}
		frame, _ := runtime.CallersFrames([]uintptr{pc}).Next()
		record, err := json.Marshal(struct {
			Tag     string `json:"tag,omitempty"`
			Level   string `json:"level"`
			Message any    `json:"message"`
			Source  struct {
				File     string `json:"file"`
				Line     int    `json:"line"`
				Function string `json:"function"`
			} `json:"source"`
		}{
			Tag:     l.node.tag,
			Level:   "SPECIAL",
			Message: payload,
			Source: struct {
				File     string `json:"file"`
				Line     int    `json:"line"`
				Function string `json:"function"`
			}{File: frame.File, Line: frame.Line, Function: frame.Function},
		})
		if err != nil {
			result = stderrors.Join(result, errors.Extend(err, "序列化Special文件记录失败"))
		} else {
			data := append(record, '\n')
			n, err := (lockedFileWriter{runtime: l.runtime, file: l.file}).Write(data)
			if err != nil {
				result = stderrors.Join(result, errors.Extend(err, "写入Special文件记录失败"))
			} else if n != len(data) {
				result = stderrors.Join(result, errors.Extend(io.ErrShortWrite, "写入Special文件记录不完整"))
			}
		}
	}
	if l.consoleEnabled == nil || l.consoleEnabled.Load() {
		if err := l.controller().write(l.node, []byte(message.Console())); err != nil {
			result = stderrors.Join(result, err)
		}
	}
	return result
}

// Capture 开始捕获当前节点及其后代的控制台输出。
func (l *Logger) Capture() error {
	if err := l.resourceStatus(); err != nil {
		return err
	}
	return l.controller().capture(l.node)
}

// Clear 清空当前捕获缓冲，但不影响已经写入的详细日志文件。不会关闭捕获状态，如需关闭应使用 [Logger.Discard]。
func (l *Logger) Clear() error {
	if err := l.resourceStatus(); err != nil {
		return err
	}
	return l.controller().clear(l.node)
}

// Buffer 返回当前捕获内容的独立副本，不会清空缓冲。
func (l *Logger) Buffer() []byte {
	if l == nil || l.node == nil || l.runtime == nil || l.runtime.isClosingOrClosed() {
		return nil
	}
	return l.controller().buffer(l.node)
}

// Done 结束当前捕获并将缓冲内容送入控制台输出队列。
func (l *Logger) Done() error {
	if err := l.resourceStatus(); err != nil {
		return err
	}
	return l.controller().finishCapture(l.node, true)
}

// Discard 结束当前捕获并丢弃缓冲内容。
func (l *Logger) Discard() error {
	if err := l.resourceStatus(); err != nil {
		return err
	}
	return l.controller().finishCapture(l.node, false)
}

// Acquire 获取控制台独占权；其他实例的控制台输出会排队等待释放。
func (l *Logger) Acquire() error {
	if err := l.resourceStatus(); err != nil {
		return err
	}
	return l.controller().acquire(l.node)
}

// Release 减少当前实例的独占深度；最终释放时刷新排队输出。
func (l *Logger) Release() error {
	if l == nil || l.node == nil {
		return ErrNotInitialized
	}
	if l.runtime == nil {
		if err := l.LastError(); err != nil {
			return err
		}
		return ErrNotInitialized
	}
	return l.controller().release(l.node)
}

func (l *Logger) resourceStatus() error {
	if l == nil || l.node == nil || l.runtime == nil {
		if l != nil {
			if err := l.LastError(); err != nil {
				return err
			}
		}
		return ErrNotInitialized
	}
	if l.runtime.isClosingOrClosed() {
		return ErrClosed
	}
	return nil
}

func (l *Logger) controller() *consoleController {
	if l.runtime != nil && l.runtime.console != nil {
		return l.runtime.console
	}
	return controller
}

// Set 动态更新级别或控制台启用状态；路径、标签和保留策略只能初始化时设置。
func (l *Logger) Set(options ...Option) error {
	if l == nil || l.runtime == nil || l.node == nil || l.consoleEnabled == nil {
		return ErrNotInitialized
	}
	if l.runtime.isClosingOrClosed() {
		return ErrClosed
	}
	cfg := l.runtime.configSnapshot()
	cfg.consoleMode = levelUnchanged
	cfg.fileMode = levelUnchanged
	cfg.consoleLevel, _ = l.ConsoleLevel()
	cfg.fileLevel, _ = l.FileLevel()
	cfg.consoleEnable = l.consoleEnabled.Load()
	original := cfg
	for _, option := range options {
		if option == nil {
			return errors.NewAnonymous("日志配置项不能为空")
		}
		if err := option(&cfg); err != nil {
			return err
		}
	}
	if cfg.store != original.store || cfg.tag != original.tag || cfg.retention != original.retention {
		return errors.NewAnonymous("存储路径、标签和保留策略只能在初始化时设置")
	}
	l.node.setLevels(cfg)
	l.consoleEnabled.Store(cfg.consoleEnable)
	return nil
}

func (n *loggerNode) setLevels(cfg config) {
	switch cfg.consoleMode {
	case levelSet:
		n.consoleLevel.Store(&cfg.consoleLevel)
	case levelInherit:
		n.consoleLevel.Store(nil)
	}
	switch cfg.fileMode {
	case levelSet:
		n.fileLevel.Store(&cfg.fileLevel)
	case levelInherit:
		n.fileLevel.Store(nil)
	}
}

func (n *loggerNode) level(console bool) (slog.Level, bool) {
	for current := n; current != nil; current = current.levelParent {
		var level *slog.Level
		if console {
			level = current.consoleLevel.Load()
		} else {
			level = current.fileLevel.Load()
		}
		if level != nil {
			return *level, current == n
		}
	}
	if console {
		return n.runtime.consoleVar.Level(), false
	}
	return n.runtime.fileVar.Level(), false
}

func (l *Logger) ConsoleLevel() (slog.Level, bool) {
	return l.node.level(true)
}

func (l *Logger) FileLevel() (slog.Level, bool) {
	return l.node.level(false)
}

// Close 关闭该实例所属的共享运行时及其所有日志文件。
func (l *Logger) Close() error {
	if l == nil || l.runtime == nil {
		return ErrNotInitialized
	}
	return l.runtime.close()
}

// LogAttrs 使用 slog.Attr 列表写入结构化日志，并直接返回输出错误。
func (l *Logger) LogAttrs(ctx context.Context, level slog.Level, message any, attrs ...slog.Attr) error {
	args := attrsToArgs(attrs)
	return l.logE(ctx, level, message, callerPC(3), args...)
}
