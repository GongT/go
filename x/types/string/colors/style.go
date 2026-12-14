package colors

import (
	"image/color"
	"strconv"
	"strings"

	"github.com/gongt/go/internal/myenv"
)

type Attr string

const (
	StInverse Attr = "7" // 反转

	StBold   Attr = "1" // 加粗
	StDim    Attr = "2" // 暗淡
	StItalic Attr = "3" // 斜体

	StBlink     Attr = "5" // 闪烁
	StFastBlink Attr = "6" // 快速闪烁
	StHidden    Attr = "8" // 隐藏

	StUnderline  Attr = "4"   // 下划线
	StDoubleline Attr = "4:2" // 双下划线
	StWave       Attr = "4:3" // 波浪线
	StDotted     Attr = "4:4" // 点状下划线
	StDashed     Attr = "4:5" // 虚线下划线
	StStrike     Attr = "9"   // 删除线
	StOverline   Attr = "53"  // 上划线
)

const (
	NotInvert Attr = "27" // 取消反转

	NotBoldDim Attr = "22" // 取消加粗
	NotItalic  Attr = "23" // 取消斜体

	NotBlink Attr = "25" // 取消闪烁

	NotUnderline Attr = "24" // 取消下划线
	NotHidden    Attr = "28" // 取消隐藏
	NotStrike    Attr = "29" // 取消删除线
	NotOverline  Attr = "55" // 取消上划线

	NotForeground Attr = "39" // 取消前景色
	NotBackground Attr = "49" // 取消背景色
)

func Not(attr Attr) Attr {
	switch attr {
	case StInverse:
		return NotInvert
	case StBold, StDim:
		return NotBoldDim
	case StItalic:
		return NotItalic
	case StBlink, StFastBlink:
		return NotBlink
	case StUnderline, StDoubleline, StWave, StDotted, StDashed:
		return NotUnderline
	case StHidden:
		return NotHidden
	case StStrike:
		return NotStrike
	case StOverline:
		return NotOverline
	default:
		panic("不支持属性: " + string(attr))
	}
}

// Style 规定一个终端文本样式，包括前景色、背景色和各种属性
type Style struct {
	Foreground color.Color // 前景色 24 位
	Background color.Color // 背景色 24 位

	Attributes map[Attr]bool // 样式属性列表

	open_buff  []byte
	close_buff []byte
}

func RGB(r, g, b uint8) color.Color {
	return color.RGBA{
		R: r,
		G: g,
		B: b,
		A: 255,
	}
}

func ToColor[T int | uint](c T) color.Color {
	return color.RGBA{
		R: uint8(c >> 16),
		G: uint8(c >> 8),
		B: uint8(c),
		A: 255,
	}
}

func C[T ~string | ~uint | ~int](c T) color.Color {
	switch v := any(c).(type) {
	case string:
		v = strings.TrimPrefix(v, "#")
		r, _ := strconv.ParseUint(v, 16, 32)
		return ToColor(uint(r))
	case uint:
		return ToColor(v)
	case int:
		return ToColor(v)
	default:
		panic("不支持的颜色类型")
	}
}

func Fore(c color.Color, attrs ...Attr) *Style {
	s := Style{
		Foreground: c,
	}
	s.Add(attrs...)
	return &s
}

func Back(c color.Color, attrs ...Attr) *Style {
	s := Style{
		Background: c,
	}
	s.Add(attrs...)
	return &s
}

// Add 添加指定的样式属性，必须是规定的 Attr 值，不能将普通字符串作为属性添加
func (s *Style) Add(attrs ...Attr) {
	if s.Attributes == nil {
		s.Attributes = make(map[Attr]bool)
	}
	for _, a := range attrs {
		s.Attributes[a] = true

		if !myenv.IsRelease {
			Not(a) // 如果不在上面列表里，Not会panic
		}
	}
	s.open_buff = nil
	s.close_buff = nil
}

// Remove 移除指定的样式属性
func (s *Style) Remove(attrs ...Attr) {
	if s.Attributes != nil {
		for _, a := range attrs {
			delete(s.Attributes, a)
		}
	}
	s.open_buff = nil
	s.close_buff = nil
}

// Reset 清空当前样式对象
func (s *Style) Reset() {
	s.Foreground = nil
	s.Background = nil

	s.Attributes = nil

	s.open_buff = nil
	s.close_buff = nil
}

func (s *Style) makeBuffers() {
	s.open_buff = make([]byte, 0, 64)
	s.close_buff = make([]byte, 0, 32)
	if s.Foreground != nil {
		s.open_buff = append(s.open_buff, "38;2;"...)
		s.open_buff = colorToStr(s.open_buff, s.Foreground)
		s.close_buff = append(s.close_buff, NotForeground...)
	}
	if s.Background != nil {
		if s.Foreground != nil {
			s.open_buff = append(s.open_buff, ';')
			s.close_buff = append(s.close_buff, ';')
		}

		s.open_buff = append(s.open_buff, "48;2;"...)
		s.open_buff = colorToStr(s.open_buff, s.Background)

		s.close_buff = append(s.close_buff, NotBackground...)
	}

	if s.Attributes != nil {
		starting := s.Foreground == nil && s.Background == nil

		// 样式序列顺序无所谓
		for attr := range s.Attributes {
			if len(attr) > 0 {
				if starting {
					starting = false
				} else {
					s.open_buff = append(s.open_buff, ';')
					s.close_buff = append(s.close_buff, ';')
				}

				s.open_buff = append(s.open_buff, attr...)
				s.close_buff = append(s.close_buff, Not(attr)...)
			}
		}
	}
}

// OpenBuff 返回转义序列（不含 CSI m）
func (s *Style) OpenBuff() (r []byte) {
	if s.open_buff == nil {
		s.makeBuffers()
	}
	return s.open_buff
}

// Open 返回转义序列（不含 CSI m）
func (s *Style) Open() (r string) {
	return string(s.OpenBuff())
}

// CloseBuff 返回关闭转义序列（不含 CSI m）
func (s *Style) CloseBuff() (r []byte) {
	if s.close_buff == nil {
		s.makeBuffers()
	}
	return s.close_buff
}

// Close 返回关闭转义序列（不含 CSI m）
func (s *Style) Close() (r string) {
	return string(s.CloseBuff())
}

func colorToStr(buff []byte, c color.Color) []byte {
	if rgba, ok := c.(color.RGBA); ok {
		buff = strconv.AppendUint(buff, uint64(rgba.R), 10)
		buff = append(buff, ';')
		buff = strconv.AppendUint(buff, uint64(rgba.G), 10)
		buff = append(buff, ';')
		buff = strconv.AppendUint(buff, uint64(rgba.B), 10)
	} else {
		r, g, b, _ := c.RGBA()
		buff = strconv.AppendUint(buff, uint64(r>>8), 10)
		buff = append(buff, ';')
		buff = strconv.AppendUint(buff, uint64(g>>8), 10)
		buff = append(buff, ';')
		buff = strconv.AppendUint(buff, uint64(b>>8), 10)
	}
	return buff
}
