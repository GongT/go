package myenv

import (
	"os"
)

// NO_TERMINAL 强制禁用任何终端特性，如颜色、光标控制等
var NO_TERMINAL bool

// NO_COLOR 无论如何都禁用颜色
//
// 当检测到 NO_COLOR 为真时，应禁用颜色输出，改为直接输出内容
//
// 如果所实现的功能带有“切换颜色”的选项，检测到 NO_COLOR 为真时，应保持颜色关闭，但不要返回错误
var NO_COLOR bool

// ENABLE_ESCAPE 启用颜色以外的转义序列
//
// 主要目的就是在CI环境下停止TUI界面，但不要影响颜色输出
var ENABLE_ESCAPE bool

func init() {
	RefreshEnv()
}

func RefreshEnv() {
	NO_TERMINAL = IsTruthy(os.Getenv("NO_TERMINAL"))
	NO_COLOR = IsTruthy(os.Getenv("NO_COLOR")) && !NO_TERMINAL
	ENABLE_ESCAPE = !NO_COLOR && !IsTruthy(os.Getenv("CI"))
}
