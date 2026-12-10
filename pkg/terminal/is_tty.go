package terminal

import (
	"os"

	"github.com/gongt/go/internal/myenv"
	"golang.org/x/term"
)

const tty_device_name = "/dev/tty"

var NO_COLOR = os.Getenv("NO_COLOR") != "" // 如果环境变量NO_COLOR被设置，则无论如何都禁用颜色，不允许设置

func IsTTY(stream *os.File) bool {
	return term.IsTerminal(int(stream.Fd()))
}

func HasTTY() bool {
	if myenv.IsWindows {
		return false
	}

	if stat, err := os.Stat(tty_device_name); err != nil {
		return false
	} else {
		return (stat.Mode() & os.ModeCharDevice) != 0
	}
}

func OpenTTY() (*os.File, error) {
	return os.OpenFile(tty_device_name, os.O_RDWR, 0)
}

// func Hyperlink(text, url string) string {
// 	return "\x1b]8;;" + url + "\x1b\\" + text + "\x1b]8;;\x1b\\"
// }
