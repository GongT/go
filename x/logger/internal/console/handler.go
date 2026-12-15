package console

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"strings"

	"github.com/gongt/go/internal/myenv"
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
		return h.write([]byte(record.Message))
	}
	record = shared.RebuildRecord(record, true)
	var line strings.Builder
	if h.state.Tag != "" {
		line.WriteByte('[')
		line.WriteString(h.state.Tag)
		line.WriteByte(']')
	}
	line.WriteByte('[')

	if myenv.ENABLE_ESCAPE {
		frame, _ := runtime.CallersFrames([]uintptr{record.PC}).Next()
		line.WriteString(terminal.HyperfileText(shared.LevelName(record.Level), frame.File, frame.Line))
	} else {
		line.WriteString(shared.LevelName(record.Level))
	}
	line.WriteString("] ")
	line.WriteString(record.Message)

	var attrs []consoleAttr
	attrs = append(attrs, h.attrs...)
	record.Attrs(func(attr slog.Attr) bool {
		attrs = append(attrs, consoleAttr{attr: attr, groups: h.groups})
		return true
	})
	for _, entry := range attrs {
		appendConsoleValue(&line, entry.groups, entry.attr)
	}
	line.WriteByte('\n')
	return h.write([]byte(line.String()))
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
