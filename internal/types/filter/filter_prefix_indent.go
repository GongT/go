package filter

import (
	"io"
	"slices"

	"github.com/gongt/go/x/ifaces"
)

type indentStack struct {
	control *indentFilter
	// 缩进字符数
	length int
	// true 表示通过 Increase 方法增加的缩进
	n bool
}

func (s *indentStack) Pop() {
	s.control.Pop(s)
}

var _ filterType = (*indentFilter)(nil)

type IndentFilter = *indentFilter

type indentFilter struct {
	driver  prefixFilter
	padding []byte
	current []byte
	stack   []*indentStack
}

func NewIndentFilter[s ifaces.StringLike](padding s) IndentFilter {
	return &indentFilter{
		padding: []byte(padding),
	}
}

/* 字符串 */

// Push 增加缩进
//
// 将返回的指针传回 [indentFilter.Pop] 方法以移除对应的缩进，返回对象的 [indentStack.Pop] 方法也可实现相同功能
func (i *indentFilter) Push[s ifaces.StringLike](str s) *indentStack {
	bytes := []byte(str)
	element := indentStack{
		control: i,
		length:  len(bytes),
	}

	i.stack = append(i.stack, &element)
	i.current = append(i.current, bytes...)
	i.driver.replacePrefixPointer(i.current)

	return &element
}

// Pop 移除指定的缩进元素
//
//   - element: 由 [indentFilter.Push] 返回的缩进元素
func (i *indentFilter) Pop(element *indentStack) {
	index := -1
	byteStart := 0
	for i, elem := range i.stack {
		if elem == element {
			index = i
			break
		}
		byteStart += elem.length
	}
	if index < 0 {
		panic("缩进控制: 未找到指定的缩进元素")
	}

	i.stack = slices.Delete(i.stack, index, index+1)
	i.current = append(i.current[:byteStart], i.current[byteStart+element.length:]...)
	i.driver.replacePrefixPointer(i.current)
}

/* 数量 */

// Increase 增加缩进
func (i *indentFilter) Increase() func() {
	r := i.Push(i.padding)
	r.n = true

	return func() {
		i.Pop(r)
	}
}

// Decrease 减少缩进
func (i *indentFilter) Decrease() {
	for _, elem := range slices.Backward(i.stack) {
		if elem.n {
			i.Pop(elem)
			return
		}
	}
	panic("缩进控制: 未找到可减少的缩进")
}

// FilterString implements [StringFilter].
func (i *indentFilter) FilterString(line string) (result string, err error) {
	return i.driver.FilterString(line)
}

// FilterStringTo implements [StringFilter].
func (i *indentFilter) FilterStringTo(out io.Writer, line string) (err error) {
	return i.driver.FilterStringTo(out, line)
}

// Filter implements [BytesFilter].
func (i *indentFilter) Filter(line []byte) (result []byte, err error) {
	return i.driver.Filter(line)
}

// FilterTo implements [BytesFilter].
func (i *indentFilter) FilterTo(out io.Writer, line []byte) (err error) {
	return i.driver.FilterTo(out, line)
}
func (i *indentFilter) Grow(n int) {
	i.driver.Grow(n)
}

func (i *indentFilter) Release() {
	i.driver.Release()
}
