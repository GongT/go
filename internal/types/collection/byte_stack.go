package collection

import "github.com/gongt/go/internal/std/danger"

type config func(s ByteStack)

type byte_stack_viewer interface {
	// At 返回任意位置的字节切片，自行检查是否越界
	At(index int) []byte
	// Peek At(len-1) 不过栈为空时返回 nil
	Peek() []byte
	// String 返回栈中所有元素拼接后的字符串
	String() string
	// Bytes 返回栈中所有元素拼接后的字节切片
	Bytes() []byte
}

type rangeObj struct {
	start int
	end   int
}

type ByteStack = *bytesStack

// BytesStack 是一个字节栈，使用一个连续的 []byte 作为底层存储
type bytesStack struct {
	data  []byte
	stack []rangeObj

	sep []byte
}

// Prefix 设置一个不可修改不可弹出的前缀
func Prefix(p []byte) config {
	return func(s ByteStack) {
		s.data = append(s.data, p...)
	}
}

// Seperator 设置栈元素之间的分隔符
//
// 分隔符会被添加到每个项目后面，如果同时设置了前缀，则前缀后面也有分隔符
func Seperator(sep []byte) config {
	return func(s ByteStack) {
		s.sep = sep
	}
}

func NewBytesStack(cfgs ...config) ByteStack {
	r := &bytesStack{
		data:  make([]byte, 0),
		stack: make([]rangeObj, 0),
	}
	for _, cfg := range cfgs {
		cfg(r)
	}
	if len(r.sep) > 0 && len(r.data) > 0 {
		r.data = append(r.data, r.sep...)
	}
	return r
}

// Push 将给定的字节切片压入栈中
func (s ByteStack) Push(data []byte) {
	start := len(s.data)
	s.data = append(s.data, data...)
	s.stack = append(s.stack, rangeObj{start: start, end: len(s.data)})

	s.data = append(s.data, s.sep...)
}

// Pop 从栈中弹出字节切片，如果栈为空则返回 nil，否则返回切片
//
// 注意此切片是引用底层数据，不可保存或修改
func (s ByteStack) Pop() []byte {
	l := len(s.stack)
	if l == 0 {
		return nil
	}
	last := s.stack[l-1]
	ref := s.data[last.start:last.end]

	s.stack = s.stack[:l-1]
	s.data = s.data[:last.start]
	return ref
}

// Len 返回栈中元素的数量
func (s ByteStack) Len() int {
	return len(s.stack)
}

// BytesLen 返回底层数据的长度
func (s ByteStack) BytesLen() int {
	return len(s.data)
}

// SafeView 返回一个安全查看器，它复制所有数据
func (s ByteStack) SafeView() byte_stack_viewer {
	return &safe_view{
		p: s,
	}
}

// View 返回一个不安全的查看器，它直接引用底层数据。不可修改或保存返回的引用。
func (s ByteStack) View() byte_stack_viewer {
	return &unsafe_view{
		p: s,
	}
}

var _ byte_stack_viewer = (*safe_view)(nil)
var _ byte_stack_viewer = (*unsafe_view)(nil)

type safe_view struct {
	p ByteStack
}

// At implements [byte_stack_viewer].
func (s *safe_view) At(index int) []byte {
	r := s.p.stack[index]
	return append([]byte(nil), s.p.data[r.start:r.end]...)
}

// Bytes implements [byte_stack_viewer].
func (s *safe_view) Bytes() []byte {
	copy := make([]byte, 0, len(s.p.data))
	copy = append(copy, s.p.data...)
	return copy
}

// Peek implements [byte_stack_viewer].
func (s *safe_view) Peek() []byte {
	l := len(s.p.stack)
	if l == 0 {
		return nil
	}
	last := s.p.stack[l-1]
	return append([]byte(nil), s.p.data[last.start:last.end]...)
}

// String implements [byte_stack_viewer].
func (s *safe_view) String() string {
	return string(s.Bytes())
}

type unsafe_view struct {
	p ByteStack
}

// At implements [byte_stack_viewer].
func (u *unsafe_view) At(index int) []byte {
	r := u.p.stack[index]
	return u.p.data[r.start:r.end]
}

// Bytes implements [byte_stack_viewer].
func (u *unsafe_view) Bytes() []byte {
	return u.p.data
}

// Peek implements [byte_stack_viewer].
func (u *unsafe_view) Peek() []byte {
	l := len(u.p.stack)
	if l == 0 {
		return nil
	}
	last := u.p.stack[l-1]
	return u.p.data[last.start:last.end]
}

// String implements [byte_stack_viewer].
func (u *unsafe_view) String() string {
	return danger.String(u.Bytes())
}
