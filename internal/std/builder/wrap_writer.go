package builder

import (
	"io"
	"unicode/utf8"

	"github.com/gongt/go/internal/std/danger"
)

var _ Writer = (*write_bridge)(nil)

// write_bridge 桥接实例，初始化前确定了各种接口可用性，避免每次调用都转换类型
//
// 如果对应接口存在，直接调用原始的，通常有优化，虽然不一定有用
type write_bridge struct {
	io.Writer
	runeBuf []byte

	writeByte   io.ByteWriter
	writeRune   RuneWriter
	writeString io.StringWriter
}

// WriteByte implements [Writer].
func (w *write_bridge) WriteByte(c byte) error {
	if w.writeByte != nil {
		return w.writeByte.WriteByte(c)
	}
	w.runeBuf[0] = c
	_, err := w.Writer.Write(w.runeBuf[:1])
	return err
}

// WriteString implements [Writer].
func (w *write_bridge) WriteString(s string) (n int, err error) {
	if w.writeString != nil {
		return w.writeString.WriteString(s)
	}
	return w.Writer.Write([]byte(s))
}

// WriteRune implements [Writer].
func (w *write_bridge) WriteRune(r rune) (n int, err error) {
	if w.writeRune != nil {
		return w.writeRune.WriteRune(r)
	}
	// Compare as uint32 to correctly handle negative runes.
	if uint32(r) < utf8.RuneSelf {
		w.runeBuf[0] = byte(r)
		return w.Writer.Write(w.runeBuf[:1])
	}
	// Fallback for multi-byte runes.
	n = utf8.EncodeRune(w.runeBuf, r)
	return w.Writer.Write(w.runeBuf[:n])
}

// ReadFrom implements [Writer].
//
// 不需要shim这个，直接用io.Copy即可，也不需要探测
func (w *write_bridge) ReadFrom(r io.Reader) (n int64, err error) {
	return io.Copy(w.Writer, r)
}

var _ Writer = (*string_bridge)(nil)

// 用于给io.Copy提供Writer
type string_bridge_byte_part struct {
	io.StringWriter
	write io.Writer
}

// string_bridge 桥接实例，和 [write_bridge]，只是优先使用输入的 WriteString
type string_bridge struct {
	string_bridge_byte_part

	runeBuf []byte

	writeByte io.ByteWriter
	writeRune RuneWriter
}

// ReadFrom implements [Writer].
func (s *string_bridge) ReadFrom(r io.Reader) (n int64, err error) {
	if s.string_bridge_byte_part.write != nil {
		return io.Copy(s.string_bridge_byte_part.write, r)
	}

	return io.Copy(&s.string_bridge_byte_part, r)
}

// Write implements [Writer].
func (s *string_bridge_byte_part) Write(b []byte) (n int, err error) {
	if s.write != nil {
		return s.write.Write(b)
	}

	return s.StringWriter.WriteString(danger.String(b))
}

// WriteByte implements [Writer].
func (s *string_bridge) WriteByte(c byte) error {
	if s.writeByte != nil {
		return s.writeByte.WriteByte(c)
	}
	s.runeBuf[0] = c
	_, err := s.Write(s.runeBuf[:1])
	return err
}

// WriteRune implements [Writer].
func (s *string_bridge) WriteRune(r rune) (n int, err error) {
	if s.writeRune != nil {
		return s.writeRune.WriteRune(r)
	}
	if uint32(r) < utf8.RuneSelf {
		if err := s.WriteByte(byte(r)); err != nil {
			return 0, err
		}
		return 1, nil
	}
	n = utf8.EncodeRune(s.runeBuf, r)
	return s.Write(s.runeBuf[:n])
}

// writer_string_writer 将 io.Writer 包装为 io.StringWriter
type writer_string_writer struct {
	io.Writer
}

func (w *writer_string_writer) WriteString(s string) (n int, err error) {
	return w.Writer.Write([]byte(s))
}
