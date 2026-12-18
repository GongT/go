package filter

import (
	"io"

	"github.com/gongt/go/internal/std/danger"
	"github.com/gongt/go/x/ifaces"
)

var _ filterType = (*prefixFilter)(nil)

type PrefixFilter = *prefixFilter

// prefixFilter 在每个输入前面追加指定前缀
type prefixFilter struct {
	buff_len int
	buffer   []byte
}

// NewPrefixFilter 创建一个新的 prefixFilter 实例
func NewPrefixFilter[s ifaces.StringLike](prefix s) PrefixFilter {
	return &prefixFilter{
		buff_len: len(prefix),
		buffer:   []byte(prefix),
	}
}

// SetPrefix 设置新的前缀，替换当前的前缀内容
func (p *prefixFilter) SetPrefix[s ifaces.StringLike](prefix s) {
	prefixBytes := []byte(prefix)
	newBuff := make([]byte, 0, len(prefixBytes))
	copy(newBuff, prefixBytes)
	p.replacePrefixPointer(newBuff)
}

func (p *prefixFilter) replacePrefixPointer(prefix []byte) {
	p.buff_len = len(prefix)
	p.buffer = prefix
}

func (p *prefixFilter) Prefix() []byte {
	return p.buffer
}

// Grow 扩展内部缓冲区容量以容纳额外的 n 字节
func (p *prefixFilter) Grow(n int) {
	if cap(p.buffer) < p.buff_len+n {
		p.buffer = append(p.buffer, make([]byte, n)...)
		p.buffer = p.buffer[:p.buff_len]
	}
}

// Release 释放内部缓冲区，重新申请一个仅包含前缀部分的
func (p *prefixFilter) Release() {
	clone := make([]byte, p.buff_len)
	copy(clone, p.buffer[:p.buff_len])
	p.buffer = clone
}

// Filter implements [BytesFilter].
func (p *prefixFilter) Filter(line []byte) (result []byte, err error) {
	p.buffer = append(p.buffer, line...)
	result = p.buffer
	p.buffer = p.buffer[:p.buff_len]
	return result, nil
}

// FilterTo implements [BytesFilter].
func (p *prefixFilter) FilterTo(out io.Writer, line []byte) (err error) {
	_, err = out.Write(p.buffer)
	if err != nil {
		return err
	}
	_, err = out.Write(line)
	return err
}

// FilterString implements [StringFilter].
func (p *prefixFilter) FilterString(line string) (result string, err error) {
	if s, err := p.Filter([]byte(line)); err != nil {
		return "", err
	} else {
		return danger.String(s), nil
	}
}

// FilterStringTo implements [StringFilter].
func (p *prefixFilter) FilterStringTo(out io.Writer, line string) (err error) {
	return p.FilterTo(out, []byte(line))
}
