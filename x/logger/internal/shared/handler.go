package shared

import (
	"fmt"
	"log/slog"

	"github.com/gongt/go/internal/string/colors"
)

const (
	MessageKey   = "logger_internal_message"
	SpecialKey   = "logger_internal_special"
	LevelTrace   = slog.LevelDebug - 4
	LevelSpecial = slog.Level(1<<31 - 1)
)

type State struct {
	Tag            string
	Level          func(console bool) slog.Level
	TagEnabled     func() bool
	ConsoleEnabled func() bool
	Check          func() error
}

func (s State) Enabled(console bool, level slog.Level) bool {
	if level > LevelSpecial {
		panic("Special级别不能经过普通slog处理器")
	}
	if console {
		if !s.ConsoleEnabled() || !s.TagEnabled() {
			return false
		}
		if level == LevelSpecial {
			return true
		}
		return level >= s.Level(true)
	}
	if level == LevelSpecial {
		return s.TagEnabled()
	}
	return level >= s.Level(false)
}

type SpecialMessage interface {
	Console() string
	JsonFile() string
}

type SpecialData struct {
	Message SpecialMessage
}

func Special(record slog.Record) (SpecialMessage, bool) {
	var message SpecialMessage
	record.Attrs(func(attr slog.Attr) bool {
		if attr.Key == SpecialKey {
			if data, ok := attr.Value.Any().(SpecialData); ok {
				message = data.Message
				return false
			}
		}
		return true
	})
	return message, message != nil
}

func UnixTimeAttr(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) == 0 && attr.Key == slog.TimeKey && attr.Value.Kind() == slog.KindTime {
		return slog.Int64(attr.Key, attr.Value.Time().Unix())
	}
	return attr
}

type MessageData struct {
	Message any
}

func RebuildRecord(record slog.Record) (slog.Record, any) {
	rebuilt := slog.NewRecord(record.Time, record.Level, record.Message, record.PC)
	var message any
	record.Attrs(func(attr slog.Attr) bool {
		if attr.Key == MessageKey {
			if value, ok := attr.Value.Any().(MessageData); ok {
				message = value.Message
				return true
			}
		}
		rebuilt.AddAttrs(attr)
		return true
	})
	return rebuilt, message
}

func FileRecord(record slog.Record) slog.Record {
	record, message := RebuildRecord(record)
	switch value := message.(type) {
	case colors.FormatterRecord:
		record.Message = value.Format()
		params := append([]any(nil), value.Params()...)
		for i, param := range params {
			if colored, ok := param.(colors.ColorString); ok {
				params[i] = colored.Monochrome()
			}
		}
		if params != nil {
			record.AddAttrs(slog.Any("params", params))
		}
	case colors.ColorString:
		record.Message = value.Monochrome()
	case fmt.Stringer:
		record.Message = value.String()
	}
	return record
}

func LevelName(level slog.Level) string {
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

func LevelColor(level slog.Level) *colors.Style {
	switch level {
	case LevelTrace:
		return colors.Fore(colors.RGB(50, 50, 50))
	case slog.LevelDebug:
		return colors.Fore(colors.RGB(125, 125, 125))
	case slog.LevelInfo:
		return nil
	case slog.LevelWarn:
		return colors.Fore(colors.RGB(170, 170, 0))
	case slog.LevelError:
		return colors.Fore(colors.RGB(255, 0, 0), colors.StBold)
	default:
		return colors.Fore(colors.RGB(200, 0, 200))
	}
}
