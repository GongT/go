// Package filter 提供各种过滤逻辑，基本上和 github.com/gongt/go/internal/std/builder 一起用
//
// 需要注意几乎所有调用全都 非线程安全
package filter

import (
	"io"

	"github.com/gongt/go/x/errors"
)

var SkipLine = errors.NewStd("跳过token，你不应该看到此内容")

// StringFilter 描述一种对字符串进行过滤的接口
type StringFilter interface {
	// FilterString
	//  - 应支持处理特殊错误 [SkipLine] 以实现跳过，或忽略该错误
	FilterString(line string) (result string, err error)
	// FilterStringTo
	//  - 应支持处理特殊错误 [SkipLine] 以实现跳过，或忽略该错误
	FilterStringTo(out io.Writer, line string) (err error)
}

// BytesFilter 描述一种对字节切片进行过滤的接口
//
//   - 实现者不可保存、修改传入的字节切片
type BytesFilter interface {
	// Filter
	//  - 应支持处理特殊错误 [SkipLine] 以实现跳过，或忽略该错误
	//  - 保存、修改返回的字节切片前，需确认实现允许
	Filter(line []byte) (result []byte, err error)
	// FilterTo
	//  - 应支持处理特殊错误 [SkipLine] 以实现跳过，或忽略该错误
	FilterTo(out io.Writer, line []byte) (err error)
}

type filterType interface {
	BytesFilter
	StringFilter
}
