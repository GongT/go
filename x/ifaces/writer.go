package ifaces

import "io"

type ModernWriter interface {
	io.Writer
	io.StringWriter
	io.ByteWriter

	WriteRune(r rune) (n int, err error)
}

type ModernWriterSized interface {
	Reset()
	Len() int
	Grow(n int)
}
