package color_builder

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gongt/go/pkg/terminal"
	"github.com/gongt/go/x/errors"
	CSI "github.com/gongt/go/x/types/string/csi"
	"github.com/gongt/go/x/types/string/padding_builder"
)

// 是一个支持切换颜色开关的字符串构建器，用于命令行输出
//   - 一般和CSI包配合使用
type ColorBuilder struct {
	padding_builder.PaddingBuilder

	colorDisabled bool
	linkDisabled  bool
}

func New(enable bool) *ColorBuilder {
	r := &ColorBuilder{
		PaddingBuilder: *padding_builder.New(),
		colorDisabled:  !enable, // 反转一次以允许SetColorEnabled设置
	}

	if terminal.NO_COLOR {
		r.colorDisabled = true
		r.SetFormatFunc(r.monochromeFormat)
	} else {
		r.SetColorEnabled(enable)
	}

	if r.colorDisabled {
		r.linkDisabled = !detect()
	}

	return r
}

// 检测是否支持超链接
func detect() bool {
	// term_prog := os.Getenv("TERM_PROGRAM")
	ci := os.Getenv("CI")
	disable_term := os.Getenv("DISABLE_TERMINAL")
	return ci == "" && disable_term == ""
}

func (b *ColorBuilder) SetColorEnabled(enable bool) {
	if terminal.NO_COLOR || b.colorDisabled == !enable {
		return
	}

	b.colorDisabled = !enable
	if enable {
		b.SetFormatFunc(fmt.Sprintf)
	} else {
		b.SetFormatFunc(b.monochromeFormat)
	}
}

func (b *ColorBuilder) IsColorEnabled() bool {
	return !b.colorDisabled
}

func (b *ColorBuilder) WriteWrap(c CSI.St, s string) {
	b.Write("%s%s%s", c, s, c.ToReset())
}
func (b *ColorBuilder) WriteWrapF(c CSI.St, s string, args ...any) {
	b.Write("%s", c)
	b.Write(s, args...)
	b.Write("%s", c.ToReset())
}

func (b *ColorBuilder) Hyperlink(text, url string) string {
	if b.colorDisabled || b.linkDisabled {
		return fmt.Sprintf("[%s](%s)", text, url)
	}
	return "\x1b]8;;" + url + "\x1b\\" + text + "\x1b]8;;\x1b\\"
}

func (b *ColorBuilder) Filelink(path string, line_char ...int) string {
	if b.colorDisabled || b.linkDisabled {
		return FormatLink(true, path, line_char...)
	}

	r := path
	if b, e := os.Getwd(); e == nil {
		if rel, e := filepath.Rel(b, path); e == nil {
			if !strings.HasPrefix(rel, ".") {
				r = "./" + rel
			} else {
				r = rel
			}
		}
	}

	r = FormatLink(true, r, line_char...)
	path = FormatLink(false, path, line_char...)

	return "\x1b]8;;file://" + path + "\x1b\\" + r + "\x1b]8;;\x1b\\"
}

func FormatLink(isDisplay bool, value string, line_char ...int) string {
	var f string
	switch len(line_char) {
	case 0:
		return value
	case 1:
		if isDisplay {
			f = "%s:%d"
		} else {
			f = "%s#L%d"
		}
		return fmt.Sprintf(f, value, line_char[0])
	case 2:
		if isDisplay {
			f = "%s:%d:%d"
		} else {
			f = "%s#L%d,%d"
		}
		return fmt.Sprintf(f, value, line_char[0], line_char[1])
	default:
		panic(errors.NewAnonymous("Filelink只能接收0到2个整数参数，代表行号和列号"))
	}
}

func (b *ColorBuilder) monochromeFormat(s string, args ...any) string {
	for i, arg := range args {
		if str, ok := arg.(string); ok {
			if strings.HasPrefix(str, "\x1b[") && strings.HasSuffix(str, "m") {
				args[i] = ""
			}
		} else if _, ok := arg.(CSI.Seq); ok {
			args[i] = ""
		} else if _, ok := arg.(CSI.St); ok {
			args[i] = ""
		}
	}
	return fmt.Sprintf(s, args...)
}
