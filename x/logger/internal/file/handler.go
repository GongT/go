package file

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"runtime"
	"slices"

	"github.com/gongt/go/internal/errors"
	"github.com/gongt/go/x/logger/internal/shared"
)

type Handler struct {
	state   shared.State
	writer  io.Writer
	handler slog.Handler
}

func New(state shared.State, writer io.Writer) *Handler {
	var handler slog.Handler = slog.NewJSONHandler(writer, &slog.HandlerOptions{
		AddSource: true,
		ReplaceAttr: func(groups []string, attr slog.Attr) slog.Attr {
			attr = shared.UnixTimeAttr(groups, attr)
			if attr.Key == slog.LevelKey {
				if value, ok := attr.Value.Any().(slog.Level); ok {
					attr.Value = slog.StringValue(shared.LevelName(value))
				}
			}
			return attr
		},
	})
	handler = handler.WithAttrs([]slog.Attr{slog.String("tag", state.Tag)})
	return &Handler{state: state, writer: writer, handler: handler}
}

func (h *Handler) Enabled(_ context.Context, level slog.Level) bool {
	return h.state.Enabled(false, level)
}

func (h *Handler) Handle(ctx context.Context, record slog.Record) error {
	if record.Level > shared.LevelSpecial {
		panic("Special级别不能经过普通slog处理器")
	}
	if err := h.state.Check(); err != nil {
		return err
	}
	if record.Level == shared.LevelSpecial {
		if message, ok := shared.Special(record); ok {
			return h.handleSpecial(message.JsonFile(), record.PC)
		}
		return h.handleSpecial(record.Message, record.PC)
	}
	return h.handler.Handle(ctx, shared.RebuildRecord(record, false))
}

func (h *Handler) handleSpecial(raw string, pc uintptr) error {
	if raw == "" {
		return nil
	}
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
		Tag:     h.state.Tag,
		Level:   "SPECIAL",
		Message: payload,
		Source: struct {
			File     string `json:"file"`
			Line     int    `json:"line"`
			Function string `json:"function"`
		}{File: frame.File, Line: frame.Line, Function: frame.Function},
	})
	if err != nil {
		return errors.Extend(err, "序列化Special文件记录失败")
	}
	data := append(record, '\n')
	n, err := h.writer.Write(data)
	if err != nil {
		return errors.Extend(err, "写入Special文件记录失败")
	}
	if n != len(data) {
		return errors.Extend(io.ErrShortWrite, "写入Special文件记录不完整")
	}
	return nil
}

func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	clone := *h
	clone.handler = h.handler.WithAttrs(slices.Clone(attrs))
	return &clone
}

func (h *Handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	clone := *h
	clone.handler = h.handler.WithGroup(name)
	return &clone
}

var _ slog.Handler = (*Handler)(nil)
