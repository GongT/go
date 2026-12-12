package fsys

import "os"

// ModeName 返回文件模式的字符串表示
func ModeName(mode os.FileMode) string {
	if mode&os.ModeDir != 0 {
		return "目录"
	} else if mode&os.ModeSymlink != 0 {
		return "符号链接"
	} else if mode&os.ModeNamedPipe != 0 {
		return "命名管道"
	} else if mode&os.ModeSocket != 0 {
		return "套接字"
	} else if mode&os.ModeDevice != 0 {
		return "设备"
	} else if mode&os.ModeCharDevice != 0 {
		return "字符设备"
	} else if mode&os.ModeIrregular != 0 {
		return "未知类型"
	} else {
		return "文件"
	}
}
