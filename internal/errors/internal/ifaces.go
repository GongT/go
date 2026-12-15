// @exported

package internal

import "github.com/gongt/go/internal/std/stacktrace"

// @private
// 基本等同于 [error] 接口
type E interface {
	error
	Detailer
	stacktrace.StackTrace
}

type MessageOverrider interface {
	OverrideMessage(string) EE
}

type AlsoBe interface {
	// 让当前错误对象也可以被判定为指定类型
	AlsoBe(error) EE
}

// @private
// 添加了各种功能的错误接口
type EE interface {
	E
	DetailerWriter
	MessageOverrider
	AlsoBe
}
