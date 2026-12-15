package terminal

import (
	"os"

	"github.com/gongt/go/internal/myenv"
	"golang.org/x/term"
)

// STDERR_TTY 表示标准错误是否连接到终端，并且启用了颜色输出和转义序列
//
// 用于切换只面向终端用户的功能，例如进度条、交互式提示等
var STDERR_TTY = myenv.ENABLE_ESCAPE && IsTTY(os.Stderr)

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
