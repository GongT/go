package colors

import (
	"fmt"
	"log/slog"
	"strings"
)

var _ ColorString = (*colorMessage)(nil)
var _ fmt.Stringer = (*colorMessage)(nil)

// colorMessage 一串字符串或 [ColorString] 的集合
type colorMessage struct {
	parts []any // 可以是 string 或 ColorString
}

func Message(parts ...any) *colorMessage {
	m := &colorMessage{}
	m.Append(parts...)
	return m
}

func (m *colorMessage) String() string {
	return m.Monochrome()
}

// LogValue 返回用于结构化日志的纯文本。
func (m *colorMessage) LogValue() slog.Value {
	return slog.StringValue(m.Monochrome())
}

func (m *colorMessage) Monochrome() string {
	var result strings.Builder
	for _, p := range m.parts {
		switch v := p.(type) {
		case ColorString:
			result.WriteString(v.Monochrome())
		case fmt.Stringer:
			result.WriteString(v.String())
		case string:
			result.WriteString(v)
		default:
			fmt.Fprintf(&result, "%v", v)
		}
	}
	return result.String()
}

func (m *colorMessage) Colorful() string {
	var result strings.Builder
	for _, p := range m.parts {
		switch v := p.(type) {
		case string:
			result.WriteString(v)
		case ColorString:
			result.WriteString(v.Colorful())
		case fmt.Stringer:
			result.WriteString(v.String())
		default:
			fmt.Fprintf(&result, "%v", v)
		}
	}
	return result.String()
}

// Append 向 colorMessage 添加新的部分，部分可以是 string、ColorString、fmt.Stringer
func (m *colorMessage) Append(parts ...any) {
	for _, p := range parts {
		switch p.(type) {
		case string, ColorString, fmt.Stringer:
			m.parts = append(m.parts, p)
		default:
			panic("colorMessage 只能包含 string、ColorString、fmt.Stringer")
		}
	}
}
