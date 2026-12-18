package console

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"strings"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/internal/string/colors"
	"github.com/gongt/go/x/logger/internal/shared"
	"github.com/gongt/go/x/system/terminal"
)

type Handler struct {
	state  shared.State
	write  func([]byte) error
	attrs  []consoleAttr
	groups []string
}

type consoleAttr struct {
	attr   slog.Attr
	groups []string
}

func New(state shared.State, write func([]byte) error) *Handler {
	return &Handler{state: state, write: write}
}

func (h *Handler) Enabled(_ context.Context, level slog.Level) bool {
	return h.state.Enabled(true, level)
}

func (h *Handler) Handle(_ context.Context, record slog.Record) error {
	if err := h.state.Check(); err != nil {
		return err
	}
	if record.Level == shared.LevelSpecial {
		if message, ok := shared.Special(record); ok {
			return h.write([]byte(message.Console()))
		}
		return h.write([]byte(shared.FileRecord(record).Message))
	}
	record, message := shared.RebuildRecord(record)
	switch value := message.(type) {
	case colors.FormatterRecord:
		params := append([]any(nil), value.Params()...)
		for i, param := range params {
			if colored, ok := param.(colors.ColorString); ok {
				if myenv.NO_COLOR {
					params[i] = colored.Monochrome()
				} else {
					params[i] = colored.Colorful()
				}
			}
		}
		record.Message = fmt.Sprintf(value.Format(), params...)
	case colors.ColorString:
		if myenv.NO_COLOR {
			record.Message = value.Monochrome()
		} else {
			record.Message = value.Colorful()
		}
	case fmt.Stringer:
		record.Message = value.String()
	}
	var line strings.Builder

	h.render_prefix(&line, record)
	line.WriteString(record.Message)

	var attrs []consoleAttr
	attrs = append(attrs, h.attrs...)
	record.Attrs(func(attr slog.Attr) bool {
		attrs = append(attrs, consoleAttr{attr: attr, groups: h.groups})
		return true
	})
	// var stackTracer stacktrace.StackTrace
	for _, entry := range attrs {
		appendConsoleValue(&line, entry.groups, entry.attr)

		// if entry.attr.Key == "err" || entry.attr.Key == "error" {
		// 	if err, ok := entry.attr.Value.Any().(stacktrace.StackTrace); ok {
		// 		stackTracer = err
		// 	}
		// }
	}
	line.WriteByte('\n')

	// 检查如果debug级别启用，则输出stack
	// if h.Enabled(nil, slog.LevelDebug) {
	// line.WriteString(stackTracer.String())
	// }

	return h.write([]byte(line.String()))
}

func (h *Handler) render_prefix(sb *strings.Builder, record slog.Record) {
	if h.state.Tag != "" {
		sb.WriteByte('[')
		sb.WriteString(h.state.Tag)
		sb.WriteByte(']')
	}
	sb.WriteByte('[')

	if myenv.ENABLE_ESCAPE {
		frame, _ := runtime.CallersFrames([]uintptr{record.PC}).Next()
		name := shared.LevelName(record.Level)
		c := shared.LevelColor(record.Level)
		if c != nil {
			name = c.Wrap(name)
		}
		sb.WriteString(terminal.HyperfileText(name, frame.File, frame.Line))
	} else {
		sb.WriteString(shared.LevelName(record.Level))
	}
	sb.WriteString("] ")
}

func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *h
	clone.attrs = append([]consoleAttr(nil), h.attrs...)
	for _, attr := range attrs {
		clone.attrs = append(clone.attrs, consoleAttr{attr: attr, groups: append([]string(nil), h.groups...)})
	}
	return &clone
}

func (h *Handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	clone := *h
	clone.groups = append(append([]string(nil), h.groups...), name)
	return &clone
}

func appendConsoleValue(line *strings.Builder, groups []string, attr slog.Attr) {
	attr.Value = attr.Value.Resolve()
	if attr.Value.Kind() == slog.KindGroup {
		if attr.Key != "" {
			groups = append(append([]string(nil), groups...), attr.Key)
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
	value := attr.Value.Any()
	if value == nil {
		value = attr.Value.String()
	}
	line.WriteByte(' ')
	line.WriteString(strings.Join(keyParts, "."))
	line.WriteByte('=')
	line.WriteString(fmt.Sprint(value))
}

var _ slog.Handler = (*Handler)(nil)
