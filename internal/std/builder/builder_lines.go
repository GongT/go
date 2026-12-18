package builder

import (
	"bytes"
	"io"

	"github.com/gongt/go/internal/types/filter"
	"github.com/gongt/go/x/errors"
)

var newline = []byte{'\n'}

var _ io.StringWriter = (*linesBuilder)(nil)
var _ io.WriteCloser = (*linesBuilder)(nil)

// flushOpt 定义了在关闭 linesBuilder 时如何处理未完成的最后一行
type flushOpt uint8

const (
	// FlushError 默认，返回 [errors.ErrUncleanClose] 错误
	FlushError flushOpt = iota
	// FlushAsIs 直接将未完成的最后一行写入目标
	FlushAsIs
	// FlushNewLine 在未完成的最后一行后追加换行符写入目标
	FlushNewLine
)

// linesBuilder 将输入数据拆分成行，分别回调并写入目标的工具
//
// 回调不包含换行符
type LinesBuilder = *linesBuilder

type linesBuilder struct {
	bWrite io.Writer
	sWrite io.StringWriter
	filter filter.BytesFilter
	buffer []byte

	FlushIncompleteLastLine flushOpt
}

// NewLines 创建一个新的 LinesBuilder，逐行调用 filter 进行处理并写入目标
func NewLines(target io.Writer, filter filter.BytesFilter) LinesBuilder {
	return &linesBuilder{
		bWrite: target,
		sWrite: ToStringWriter(target),
		filter: filter,
	}
}

// WriteString implements [io.StringWriter].
func (b *linesBuilder) WriteString(s string) (n int, err error) {
	return b.Write([]byte(s))
}

func (b *linesBuilder) Close() error {
	if len(b.buffer) > 0 {
		switch b.FlushIncompleteLastLine {
		case FlushAsIs:
			_, err := b.bWrite.Write(b.buffer)
			if err != nil {
				return err
			}
		case FlushNewLine:
			_, err := b.bWrite.Write(append(b.buffer, newline...))
			if err != nil {
				return err
			}
		default:
			return errors.ErrUncleanClose.New("缓冲区未清空")
		}
	}
	return nil
}

// Flush 如果当前缓冲区有数据则立即写入此行
func (b *linesBuilder) Flush() error {
	if len(b.buffer) == 0 {
		return nil
	}

	_, err := b.bWrite.Write(newline)
	return err
}

// Write implements [io.WriteCloser].
func (b *linesBuilder) Write(p []byte) (count int, err error) {
	for {
		length := bytes.IndexByte(p, '\n')
		total := len(p)
		if length < 0 {
			if total > 0 {
				// 没有找到换行符，保存剩余数据，需复制
				b.buffer = append(b.buffer, p...)
			}
			return count + total, nil
		}

		line := p[:length]
		if length < total {
			p = p[length+1:]
		} else { // 换行符刚好在最后
			p = p[:0]
		}

		if len(b.buffer) != 0 {
			// 连接上次未完成的行，line和buffer可能同地址，注意只读
			line = append(b.buffer, line...)
			b.buffer = b.buffer[:0]
		}

		var result []byte
		if result, err = b.filter.Filter(line); err != nil {
			if err == filter.SkipLine {
				goto NEXT
			}
			return count, err
		}

		_, err = b.bWrite.Write(result)
		if err != nil {
			return count, err
		}

		_, err = b.bWrite.Write(newline)
		if err != nil {
			return count, err
		}
	NEXT:
		count += length + 1
	}
}
