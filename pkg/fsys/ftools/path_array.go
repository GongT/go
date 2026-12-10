package ftools

import (
	"iter"

	"github.com/gongt/go/internal/myenv"
)

type PathArray interface {
	// Add 将路径添加到数组中，如果数组中不存在该路径则返回 true，否则返回 false
	Add(paths string) bool

	// AddForce 和 [Add] 相同，如果存在还会将其移动到数组末尾
	AddForce(paths string) bool

	// AddBefore 将路径添加到数组开头
	AddBefore(paths string) bool

	// AddBeforeForce 和 [AddBefore] 相同，如果存在还会将其移动到数组开头
	AddBeforeForce(paths string) bool

	// Delete 将路径从数组中删除，如果数组中存在该路径则返回 true，否则返回 false
	Delete(paths string) bool

	// Contains 判断路径数组中是否包含指定路径
	Contains(path string) bool

	// Normalize 将路径标准化为当前平台的风格，不改变当前对象
	Normalize(path string) string

	// Split 将路径按照分隔符拆分为多个部分，不改变当前对象
	Split(path string) []string

	// Items 返回路径数组中的所有路径
	Items() []string

	// Iterate 遍历所有路径
	Iterate() iter.Seq[string]

	// Len 返回路径数组的长度
	Len() int

	// String 返回路径数组的字符串表示，使用当前对象的分隔符连接各个路径部分
	String() string
}

// NewPathArrayWindows 创建一个 Windows 路径数组实例
//
// - 序列化时将分隔符转为 `\`
// - 输入可以使用 `/` 或 `\` 作为分隔符
// - 数组以 `;` 分隔
func NewPathArrayWindows(inputs string) PathArray {
	p := &pathArrayWin{
		inputs: []string{},
		lowers: []string{},
	}
	p.Add(inputs)
	return p
}

// NewPathArrayPosix 创建一个 POSIX 路径数组实例
//
// - 序列化时将分隔符转为 `/`
// - 输入必须使用 `/` 作为分隔符
// - 数组以 `:` 分隔
func NewPathArrayPosix(inputs string) PathArray {
	p := &pathArrayPosix{
		paths: []string{},
	}
	p.Add(inputs)
	return p
}

func NewPathArray(inputs string) PathArray {
	if myenv.IsWindows {
		return NewPathArrayWindows(inputs)
	}
	return NewPathArrayPosix(inputs)
}
