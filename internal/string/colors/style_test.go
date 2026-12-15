package colors

import (
	"image/color"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/assert"
)

func TestStyleEmpty(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 空样式不应产生任何转义序列。
	style := &Style{}
	assert.Empty(t, style.Open())
	assert.Empty(t, style.Close())
	assert.Empty(t, style.OpenBuff())
	assert.Empty(t, style.CloseBuff())
}

func TestStyleForegroundAndBackground(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 真彩色前景色和背景色应使用 38/48 序列。
	style := &Style{
		Foreground: color.RGBA{R: 12, G: 34, B: 56, A: 255},
		Background: color.RGBA{R: 78, G: 90, B: 123, A: 255},
	}
	assert.Equal(t, "38;2;12;34;56;48;2;78;90;123", style.Open())
	assert.Equal(t, "39;49", style.Close())
}

func TestStyleGenericColor(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 应支持实现 color.Color 的其他颜色类型，而不仅限于 color.RGBA。
	style := &Style{Foreground: color.NRGBA{R: 1, G: 2, B: 3, A: 255}}
	assert.Equal(t, "38;2;1;2;3", style.Open())
}

func TestStyleMultipleAttributes(t *testing.T) {
	defer mytest.StartTesting(t)()

	// map 不保证遍历顺序，因而多属性测试只检查是否包含各自序列。
	style := &Style{}
	style.Add(StBold, StItalic, StUnderline)

	open := style.Open()
	close := style.Close()
	assert.Contains(t, open, "1")
	assert.Contains(t, open, "3")
	assert.Contains(t, open, "4")
	assert.Contains(t, close, "22")
	assert.Contains(t, close, "23")
	assert.Contains(t, close, "24")
}

func TestStyleUnderlineVariants(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 所有下划线变体应在关闭时使用取消下划线序列。
	variants := []Attr{StUnderline, StDoubleline, StWave, StDotted, StDashed}
	for _, attr := range variants {
		style := &Style{}
		style.Add(attr)
		assert.NotEmpty(t, style.Open())
		assert.Equal(t, "24", style.Close())
	}
}

func TestStyleAddRemoveReset(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 修改属性后缓存应失效，并反映最新状态。
	style := &Style{}
	style.Add(StBold)
	assert.Contains(t, style.Open(), "1")
	style.Remove(StBold)
	assert.Empty(t, style.Open())
	assert.Empty(t, style.Close())

	style.Add(StItalic)
	style.Reset()
	assert.Empty(t, style.Open())
	assert.Empty(t, style.Close())
}
