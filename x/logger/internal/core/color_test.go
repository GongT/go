package core

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/gongt/go/internal/string/colors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type observedColor struct {
	colorCalls int
}

func (c *observedColor) String() string     { return "文本" }
func (c *observedColor) Monochrome() string { return "文本" }
func (c *observedColor) Colorful() string {
	c.colorCalls++
	return "\x1b[1m文本\x1b[22m"
}

func TestMessageColorRouting(t *testing.T) {
	defer mytest.StartTesting(t)()
	previousColor, previousEscape := myenv.NO_COLOR, myenv.ENABLE_ESCAPE
	myenv.NO_COLOR, myenv.ENABLE_ESCAPE = false, false
	defer func() { myenv.NO_COLOR, myenv.ENABLE_ESCAPE = previousColor, previousEscape }()
	require.NoError(t, ApplyTags("*"))
	var output bytes.Buffer
	rt, logger := testLogger(t, &output)
	colored := &observedColor{}

	// 只有文件输出时，消息和格式参数均不触发彩色渲染。
	require.NoError(t, logger.Set(DisableConsole()))
	require.NoError(t, logger.LogE(context.Background(), LevelInfo, colored))
	require.NoError(t, logger.LogE(context.Background(), LevelInfo, colors.Fmt("值=%s", colored)))
	assert.Zero(t, colored.colorCalls)
	assert.Empty(t, output.String())

	// 控制台根据颜色设置渲染，文件始终保留纯文本和原始格式参数。
	require.NoError(t, logger.Set(ConsoleEnabled(true)))
	logger.Info(colored)
	logger.Info(colors.Fmt("值=%s", colored))
	assert.Equal(t, 2, colored.colorCalls)
	assert.Contains(t, output.String(), "\x1b[1m文本\x1b[22m")
	myenv.NO_COLOR = true
	logger.Info(colored)
	logger.Info(colors.Fmt("值=%s", colored))
	assert.Equal(t, 2, colored.colorCalls)
	assert.Contains(t, output.String(), "[svc][INFO] 值=文本")

	// 结构化颜色属性在分组内通过 slog 序列化为纯文本。
	style := &colors.Style{}
	style.Add(colors.StBold)
	logger.WithGroup("group").Info("属性消息", "color", colors.S("属性", style))

	// 特殊级别保留原始输出语义，普通不支持的消息仍返回错误。
	require.NoError(t, logger.LogE(context.Background(), LevelSpecial, colored))
	assert.ErrorContains(t, logger.LogE(context.Background(), LevelInfo, 123), "不支持的日志消息类型")
	require.NoError(t, rt.close())
	data, err := os.ReadFile(rt.mainFile.path)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	require.Len(t, lines, 9)
	for i, line := range lines {
		var record map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &record))
		assert.NotContains(t, line, `\u001b`)
		if i == 7 {
			assert.Equal(t, "文本", record["msg"])
		} else if i == 8 {
			assert.Contains(t, record["msg"], "不支持的日志消息类型")
		} else if i == 6 {
			assert.Equal(t, map[string]any{"color": "属性"}, record["group"])
		} else if i%2 == 0 {
			assert.Equal(t, "文本", record["msg"])
		} else {
			assert.Equal(t, "值=%s", record["msg"])
			assert.Equal(t, []any{"文本"}, record["params"])
		}
	}
}
