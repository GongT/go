package terminal

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"sync"

	"github.com/gongt/go/internal/myenv"
	"github.com/savioxavier/termlink"
)

// SupportsHyperlink 表示（环境变量决定的）终端是否支持超链接
var SupportsHyperlink = sync.OnceValue(termlink.SupportsHyperlinks)

func formatMono(display, location string, line_col ...int) string {
	switch len(line_col) {
	case 2:
		return fmt.Sprintf("[%s](%s:%d:%d)", display, location, line_col[0], line_col[1])
	case 1:
		return fmt.Sprintf("[%s](%s:%d)", display, location, line_col[0])
	case 0:
		return fmt.Sprintf("[%s](%s)", display, location)
	default:
		panic("行列号参数错误，最多2个")
	}
}

func formatMonoBoth(display, location string, line_col ...int) string {
	switch len(line_col) {
	case 2:
		return fmt.Sprintf("[%s:%d:%d](%s:%d:%d)", display, line_col[0], line_col[1], location, line_col[0], line_col[1])
	case 1:
		return fmt.Sprintf("[%s:%d](%s:%d)", display, line_col[0], location, line_col[0])
	case 0:
		return fmt.Sprintf("[%s](%s)", display, location)
	default:
		panic("行列号参数错误，最多2个")
	}
}

func formatOne(text string, line_col ...int) string {
	switch len(line_col) {
	case 2:
		return fmt.Sprintf("%s:%d:%d", text, line_col[0], line_col[1])
	case 1:
		return fmt.Sprintf("%s:%d", text, line_col[0])
	case 0:
		return text
	default:
		panic("行列号参数错误，最多2个")
	}
}

func formatLink(display, url string, line_col ...int) string {
	switch len(line_col) {
	case 2:
		url = fmt.Sprintf("%s#L%d,%d", url, line_col[0], line_col[1])
	case 1:
		url = fmt.Sprintf("%s#L%d", url, line_col[0])
	case 0:
		//
	default:
		panic("行列号参数错误，最多2个")
	}
	return fmt.Sprintf("\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", url, display)
}

// Hyperlink 返回可以点击的超链接url，如果终端不支持则返回普通文本
func Hyperlink(url string) string {
	return HyperlinkText(url, url)
}

// HyperlinkText 返回一个带有超链接的文本，如果终端不支持则返回普通文本
func HyperlinkText(text, url string) string {
	if !STDERR_TTY || !SupportsHyperlink() {
		return formatMono(text, url)
	}
	return HyperlinkForce(text, url)
}

// HyperlinkForce 返回一个带有超链接的文本
func HyperlinkForce(text, url string) string {
	return fmt.Sprintf("\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", url, text)
}

// Hyperfile 返回一个指向文件的超链接，如果终端不支持则返回普通文本
func Hyperfile(path string, line_col ...int) string {
	return HyperfileText(formatOne(path, line_col...), path, line_col...)
}

// HyperfileText 返回一个带有超链接的文本，如果终端不支持则返回普通文本
func HyperfileText(text, path string, line_col ...int) string {
	if !STDERR_TTY || !SupportsHyperlink() {
		return formatMonoBoth(text, path, line_col...)
	}

	return HyperfileForce(text, path, line_col...)
}

// HyperfileForce 返回一个指向文件的超链接
func HyperfileForce(text, path string, line_col ...int) string {
	if !filepath.IsAbs(path) {
		panic("HyperfileForce: 文件路径必须是绝对路径")
	}
	if myenv.IsWindows {
		path = "/" + strings.ReplaceAll(path, "\\", "/")
	}

	u := url.URL{Scheme: "file", Path: path}
	return formatLink(text, u.String(), line_col...)
}
