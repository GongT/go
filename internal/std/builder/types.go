package builder

import (
	"io"
)

type RuneWriter interface {
	WriteRune(r rune) (n int, err error)
}

type singleWriter interface {
	RuneWriter
	io.ByteWriter
}

// Writer 是一个包含所有标准库中存在的写入器接口的类型
type Writer interface {
	io.Writer
	io.ReaderFrom
	io.StringWriter
	singleWriter
}

// Seeker 是一个包含所有寻址方法的接口
type Seeker interface {
	io.Seeker
	io.WriterAt
}

// SeekWriter = [Writer] + [Seeker]
type SeekWriter interface {
	Writer
	Seeker
}

// Sizer 表示写入器可获取长度
type Sizer interface {
	Len() int
}
