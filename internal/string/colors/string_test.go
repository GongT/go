package colors

import (
	"fmt"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/assert"
)

func TestColorString(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 单色与彩色字符串应分别暴露纯文本和样式化文本。
	style := &Style{}
	style.Add(StBold)

	monochrome := String("hello")
	assert.Equal(t, "hello", monochrome.String())
	assert.Equal(t, "hello", monochrome.Colorful())
	assert.Equal(t, "hello", monochrome.Monochrome())

	colorful := S("hello", style)
	assert.Equal(t, "hello", colorful.Monochrome())
	assert.Equal(t, "\x1b[1mhello\x1b[22m", colorful.Colorful())
}

func TestNewColorfulNilStyle(t *testing.T) {
	defer mytest.StartTesting(t)()

	// nil 样式应保持为普通文本，而不是解引用 nil。
	colorful := S("hello", nil)
	assert.Equal(t, "hello", colorful.Colorful())
}

func TestColorMessage(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 消息应按顺序组合字符串、fmt.Stringer 和 ColorString。
	message := Message(
		"a",
		fmt.Stringer(stringer("b")),
		String("c"),
	)
	assert.Equal(t, "abc", message.String())
	assert.Equal(t, "abc", message.Monochrome())
	assert.Equal(t, "abc", message.Colorful())
}

func TestColorMessageRejectsUnsupportedPart(t *testing.T) {
	defer mytest.StartTesting(t)()

	// Append 不接受无法转换为字符串的任意类型。
	message := Message()
	assert.Panics(t, func() {
		message.Append(42)
	})
}

type stringer string

func (s stringer) String() string {
	return string(s)
}
