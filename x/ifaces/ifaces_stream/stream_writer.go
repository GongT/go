package ifaces_stream

import (
	"io"

	"github.com/gongt/go/x/ifaces"
)

type wrapWriter struct {
	io.Writer
}

func ModernizeWriter(w io.Writer) ifaces.ModernWriter {
	if mw, ok := w.(ifaces.ModernWriter); ok {
		return mw
	}
	return WrapWriter(w)
}

func WrapWriter(w io.Writer) ifaces.ModernWriter {
	return &wrapWriter{w}
}

func (w *wrapWriter) WriteString(s string) (n int, err error) {
	return w.Write([]byte(s))
}

func (w *wrapWriter) WriteByte(c byte) error {
	_, err := w.Write([]byte{c})
	return err
}

func (w *wrapWriter) WriteRune(r rune) (n int, err error) {
	return w.Write([]byte(string(r)))
}
