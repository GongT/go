package logger

import (
	"context"
	stderrors "errors"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"

	"github.com/gongt/go/x/system/terminal"
)

const internalMessageKey = "logger_internal_message"

// messageData 保存供控制台渲染的消息和供文件输出的格式化参数。
type messageData struct {
	console string
	params  []any
}

// routingHandler 按级别和标签将记录路由到文件与控制台处理器。
type routingHandler struct {
	node           *loggerNode
	runtime        *runtimeState
	file           slog.Handler
	console        *consoleHandler
	consoleEnabled *atomic.Bool
}

type nodeLevel struct {
	node    *loggerNode
	console bool
}

func (l nodeLevel) Level() slog.Level {
	level, _ := l.node.level(l.console)
	return level
}

func (h *routingHandler) Enabled(_ context.Context, level slog.Level) bool {
	if level == LevelSpecial {
		return h.consoleEnabled.Load() && tagEnabledFor(h.node)
	}
	if h.file != nil && h.file.Enabled(context.Background(), level) {
		return true
	}
	consoleLevel, _ := h.node.level(true)
	return h.consoleEnabled.Load() && level >= consoleLevel && tagEnabledFor(h.node)
}

func (h *routingHandler) Handle(ctx context.Context, record slog.Record) error {
	if record.Level >= LevelSpecial {
		panic("Special级别不能经过普通slog处理器")
	}
	if h.runtime.isClosingOrClosed() {
		return ErrClosed
	}
	var result error
	if h.file != nil && h.file.Enabled(ctx, record.Level) {
		fileRecord := rebuildRecord(record, false)
		if err := h.file.Handle(ctx, fileRecord); err != nil {
			result = stderrors.Join(result, err)
		}
	}
	consoleLevel, _ := h.node.level(true)
	if h.consoleEnabled.Load() && record.Level >= consoleLevel && tagEnabledFor(h.node) {
		consoleRecord := rebuildRecord(record, true)
		if err := h.console.Handle(ctx, consoleRecord); err != nil {
			result = stderrors.Join(result, err)
		}
	}
	return result
}

func rebuildRecord(record slog.Record, forConsole bool) slog.Record {
	rebuilt := slog.NewRecord(record.Time, record.Level, record.Message, record.PC)
	var data *messageData
	record.Attrs(func(attr slog.Attr) bool {
		if attr.Key == internalMessageKey {
			if value, ok := attr.Value.Any().(messageData); ok {
				copy := value
				data = &copy
			}
			return true
		}
		rebuilt.AddAttrs(attr)
		return true
	})
	if data != nil {
		if forConsole {
			rebuilt.Message = data.console
		} else if data.params != nil {
			rebuilt.AddAttrs(slog.Any("params", data.params))
		}
	}
	return rebuilt
}

func (h *routingHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *h
	clone.file = h.file.WithAttrs(attrs)
	clone.console = h.console.WithAttrs(attrs).(*consoleHandler)
	return &clone
}

func (h *routingHandler) WithGroup(name string) slog.Handler {
	clone := *h
	clone.file = h.file.WithGroup(name)
	clone.console = h.console.WithGroup(name).(*consoleHandler)
	return &clone
}

// consoleHandler 将 slog 记录渲染为控制台可读行。
type consoleHandler struct {
	node       *loggerNode
	tag        string
	controller *consoleController
	attrs      []consoleAttr
	groups     []string
}

// consoleAttr 保存属性及其创建时的分组路径。
type consoleAttr struct {
	attr   slog.Attr
	groups []string
}

func (h *consoleHandler) Enabled(_ context.Context, _ slog.Level) bool {
	return true
}

func (h *consoleHandler) Handle(_ context.Context, record slog.Record) error {
	var line strings.Builder
	if h.tag != "" {
		line.WriteByte('[')
		line.WriteString(h.tag)
		line.WriteByte(']')
	}
	line.WriteByte('[')
	line.WriteString(levelName(record.Level))
	line.WriteString("] ")
	line.WriteString(record.Message)

	var attrs []consoleAttr
	attrs = append(attrs, h.attrs...)
	record.Attrs(func(attr slog.Attr) bool {
		attrs = append(attrs, consoleAttr{attr: attr, groups: h.groups})
		return true
	})
	for _, entry := range attrs {
		appendConsoleAttr(&line, entry)
	}
	line.WriteByte('\n')
	return h.controller.write(h.node, []byte(line.String()))
}

func (h *consoleHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *h
	clone.attrs = append([]consoleAttr(nil), h.attrs...)
	for _, attr := range attrs {
		clone.attrs = append(clone.attrs, consoleAttr{attr: attr, groups: append([]string(nil), h.groups...)})
	}
	return &clone
}

func (h *consoleHandler) WithGroup(name string) slog.Handler {
	clone := *h
	clone.groups = append(append([]string(nil), h.groups...), name)
	return &clone
}

func appendConsoleAttr(line *strings.Builder, entry consoleAttr) {
	groups := append([]string(nil), entry.groups...)
	appendConsoleValue(line, groups, entry.attr)
}

func appendConsoleValue(line *strings.Builder, groups []string, attr slog.Attr) {
	attr.Value = attr.Value.Resolve()
	if attr.Value.Kind() == slog.KindGroup {
		if attr.Key != "" {
			groups = append(groups, attr.Key)
		}
		for _, child := range attr.Value.Group() {
			appendConsoleValue(line, groups, child)
		}
		return
	}
	if attr.Key == "" || attr.Value.Kind() == slog.KindAny && attr.Value.Any() == nil {
		return
	}
	if attr.Value.Kind() == slog.KindString && attr.Value.String() == "" {
		return
	}
	keyParts := make([]string, 0, len(groups)+1)
	for _, group := range groups {
		if group != "" {
			keyParts = append(keyParts, group)
		}
	}
	keyParts = append(keyParts, attr.Key)
	key := strings.Join(keyParts, ".")
	value := attr.Value.Any()
	if value == nil {
		value = attr.Value.String()
	}
	line.WriteByte(' ')
	line.WriteString(key)
	line.WriteByte('=')
	line.WriteString(fmt.Sprint(value))
}

func levelName(level slog.Level) string {
	switch level {
	case LevelTrace:
		return "TRACE"
	case slog.LevelDebug:
		return "DEBUG"
	case slog.LevelInfo:
		return "INFO"
	case slog.LevelWarn:
		return "WARN"
	case slog.LevelError:
		return "ERROR"
	default:
		return fmt.Sprintf("LEVEL(%d)", level)
	}
}

func terminalColorEnabled() bool {
	// 日志是否使用终端颜色，只取决于 NO_COLOR，与是否真的有终端无关
	return !terminal.NO_COLOR
}

// guardedHandler 拒绝将 Special 级别记录交给普通序列化器。
type guardedHandler struct {
	handler slog.Handler
}

func (h guardedHandler) Enabled(ctx context.Context, level slog.Level) bool {
	if level >= LevelSpecial {
		panic("Special级别不能经过普通slog处理器")
	}
	return h.handler.Enabled(ctx, level)
}

func (h guardedHandler) Handle(ctx context.Context, record slog.Record) error {
	if record.Level >= LevelSpecial {
		panic("Special级别不能经过普通slog处理器")
	}
	return h.handler.Handle(ctx, record)
}

func (h guardedHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return guardedHandler{handler: h.handler.WithAttrs(attrs)}
}

func (h guardedHandler) WithGroup(name string) slog.Handler {
	return guardedHandler{handler: h.handler.WithGroup(name)}
}

var _ slog.Handler = (*routingHandler)(nil)
var _ slog.Handler = (*consoleHandler)(nil)
var _ slog.Handler = guardedHandler{}
