package terminal

import (
	"os"

	"github.com/gongt/go/internal/myenv"
	"golang.org/x/term"
)

// NO_TERMINAL 强制禁用任何终端特性，如颜色、光标控制等
var NO_TERMINAL = myenv.IsTruthy(os.Getenv("NO_TERMINAL"))

// NO_COLOR 无论如何都禁用颜色
//
// 当检测到 NO_COLOR 为真时，应禁用颜色输出，改为直接输出内容
//
// 如果所实现的功能带有“切换颜色”的选项，检测到 NO_COLOR 为真时，应保持颜色关闭，但不要返回错误
var NO_COLOR = myenv.IsTruthy(os.Getenv("NO_COLOR")) && !NO_TERMINAL

// ENABLE_ESCAPE 启用颜色以外的转义序列
//
// 主要目的就是在CI环境下停止TUI界面，但不要影响颜色输出
var ENABLE_ESCAPE = !NO_COLOR && !myenv.IsTruthy(os.Getenv("CI"))

// STDERR_TTY 表示标准错误是否连接到终端，并且启用了颜色输出和转义序列
//
// 用于切换只面向终端用户的功能，例如进度条、交互式提示等
var STDERR_TTY = ENABLE_ESCAPE && IsTTY(os.Stderr)

// IsTTY 返回给定文件流是否连接到终端
func IsTTY(stream *os.File) bool {
	return term.IsTerminal(int(stream.Fd()))
}

// HasTTY 返回系统是否有可用的终端设备
func HasTTY() bool {
	if myenv.IsWindows {
		return true // Windows 的 //./CON 设备总是可用的终端……吗？
	}

	if stat, err := os.Stat(myenv.TTYDevicePath); err != nil {
		return false
	} else {
		return (stat.Mode() & os.ModeCharDevice) != 0
	}
}

func OpenTTY() (*os.File, error) {
	return os.OpenFile(myenv.TTYDevicePath, os.O_RDWR, 0)
}

func Width(stream *os.File) int {
	if w, _, err := term.GetSize(int(stream.Fd())); err == nil && w > 0 {
		return w
	}
	return 80
}
