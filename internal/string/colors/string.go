package colors

import (
	"fmt"
	"log/slog"
)

type ColorString interface {
	// 等同于 [ColorString.Monochrome] 方法
	String() string

	// Monochrome 返回不带颜色的原始字符串
	Monochrome() string

	// Colorful 返回带颜色的字符串
	Colorful() string
}

var _ ColorString = (*colorStr)(nil)
var _ fmt.Stringer = (*colorStr)(nil)

const CSI = "\x1b["

type colorStr struct {
	string
	Style *Style
}

// String 创建一个默认样式的 [ColorString] 可随后修改
func String(s string) ColorString {
	return colorStr{string: s, Style: &Style{}}
}

// S 创建一个带指定样式的 [ColorString]
func S(s string, style *Style) ColorString {
	if style == nil {
		style = &Style{}
	}
	return colorStr{string: s, Style: style}
}

func (c colorStr) String() string {
	return c.string
}

// LogValue 返回用于结构化日志的纯文本。
func (c colorStr) LogValue() slog.Value {
	return slog.StringValue(c.Monochrome())
}

func (c colorStr) Monochrome() string {
	return c.string
}

func (c colorStr) Colorful() string {
	if c.Style == nil {
		return c.string
	}

	open := c.Style.Open()
	close := c.Style.Close()
	if open == "" && close == "" {
		return c.string
	}
	return CSI + open + "m" + c.string + CSI + close + "m"
}
