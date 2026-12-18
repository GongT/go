package colors

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestSlogColorValues(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 标准 slog 对各类彩色值序列化为无控制序列的字符串。
	style := &Style{}
	style.Add(StBold)
	colored := S("值", style)
	raw := Raw("\x1b[1m", "原始", "\x1b[22m")
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	logger.Info("消息", "string", colored, "format", Fmt("值=%s", colored), "message", Message("前", colored), "raw", &raw)
	var record map[string]any
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(output.Bytes()), &record))
	assert.Equal(t, "值", record["string"])
	assert.Equal(t, "值=值", record["format"])
	assert.Equal(t, "前值", record["message"])
	assert.Equal(t, "原始", record["raw"])
}

type stringer string

func (s stringer) String() string {
	return string(s)
}
