package colors

import (
	"fmt"
	"log/slog"
)

var _ ColorString = (*colorFormat)(nil)
var _ FormatterRecord = (*colorFormat)(nil)

type FormatterRecord interface {
	// Format 返回格式化字符串
	Format() string

	// Params 返回格式化字符串的参数列表
	Params() []any

	fmt.Stringer
}

// colorFormat 记录一个格式化字符串及其内容，延迟到实际使用时再进行格式化
type colorFormat struct {
	format string
	parts  []any // 可以是 string 或 ColorString
}

func Format(format string, parts ...any) *colorFormat {
	return Fmt(format, parts...)
}

func Fmt(format string, parts ...any) *colorFormat {
	return &colorFormat{
		format: format,
		parts:  parts,
	}
}

// Colorful implements [ColorString].
func (c *colorFormat) Colorful() string {
	return fmt.Sprintf(c.format, c.convert_parts(true)...)
}

// Monochrome implements [ColorString].
func (c *colorFormat) Monochrome() string {
	return fmt.Sprintf(c.format, c.convert_parts(false)...)
}

// String implements [ColorString].
func (c *colorFormat) String() string {
	return fmt.Sprintf(c.format, c.convert_parts(false)...)
}

// LogValue 返回用于结构化日志的纯文本。
func (c *colorFormat) LogValue() slog.Value {
	return slog.StringValue(c.Monochrome())
}

// Format implements [FormatterRecord].
func (c *colorFormat) Format() string {
	return c.format
}

// Params implements [FormatterRecord].
func (c *colorFormat) Params() []any {
	return c.parts
}

// String implements [ColorString].
func (c *colorFormat) convert_parts(color bool) []any {
	result := make([]any, len(c.parts))
	for i, p := range c.parts {
		switch v := p.(type) {
		case string:
			result[i] = v
		case ColorString:
			if color {
				result[i] = v.Colorful()
			} else {
				result[i] = v.Monochrome()
			}
		default:
			result[i] = v
		}
	}
	return result
}
