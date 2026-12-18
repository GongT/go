package colors

import "log/slog"

type rawStr struct {
	prefix  string
	data    string
	postfix string
}

var _ ColorString = (*rawStr)(nil)

func Raw(pre, str, post string) rawStr {
	return rawStr{
		prefix:  pre,
		data:    str,
		postfix: post,
	}
}

// Colorful implements [ColorString].
func (r *rawStr) Colorful() string {
	return r.prefix + r.data + r.postfix
}

// Monochrome implements [ColorString].
func (r *rawStr) Monochrome() string {
	return r.data
}

// String implements [ColorString].
func (r *rawStr) String() string {
	return r.Monochrome()
}

// LogValue 返回用于结构化日志的纯文本。
func (r *rawStr) LogValue() slog.Value {
	return slog.StringValue(r.Monochrome())
}

var _ ColorString = (rawEscape)("")

type rawEscape string

func RawEscape(escape string) rawEscape {
	return rawEscape(escape)
}

// Colorful implements [ColorString].
func (r rawEscape) Colorful() string {
	return string(r)
}

// Monochrome implements [ColorString].
func (r rawEscape) Monochrome() string {
	return ""
}

// String implements [ColorString].
func (r rawEscape) String() string {
	return ""
}
