package terminal

import (
	"os"

	"github.com/gongt/go/internal/myenv"
	"golang.org/x/term"
)

// NO_TERMINAL 强制禁用任何终端特性，如颜色、光标控制等
var NO_TERMINAL = myenv.IsTruthy(os.Getenv("NO_TERMINAL"))

// 如果环境变量NO_COLOR被设置，则无论如何都禁用颜色，不允许设置
var NO_COLOR = myenv.IsTruthy(os.Getenv("NO_COLOR")) && !NO_TERMINAL

// 启用颜色以外的转义序列
//   - NO_TERMINAL == falsy
//   - CI == falsy
//   - NO_COLOR == falsy
var ENABLE_ESCAPE = !NO_COLOR && !myenv.IsTruthy(os.Getenv("CI"))

// STDERR_TTY 表示标准错误是否连接到终端，并且启用了颜色输出
var STDERR_TTY = !NO_COLOR && ENABLE_ESCAPE && IsTTY(os.Stderr)

// IsTTY 返回给定文件流是否连接到终端
func IsTTY(stream *os.File) bool {
	return term.IsTerminal(int(stream.Fd()))
}

// HasTTY 返回系统是否有可用的终端设备
func HasTTY() bool {
	if myenv.IsWindows {
		return false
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
