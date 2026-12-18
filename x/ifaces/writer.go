package ifaces

import "io"

// Deprecated: 已重写 -> internal/std/builder/dynamic.go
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
