package builder

import (
	"io"
	"unicode/utf8"
)

// Modernize 返回一个实现了所有接口的超级写入器
func Modernize(w io.Writer) Writer {
	if fw, ok := w.(Writer); ok {
		return fw
	}

	sw, _ := w.(io.StringWriter)
	bw, _ := w.(io.ByteWriter)
	rw, _ := w.(RuneWriter)

	return &write_bridge{
		Writer:      w,
		runeBuf:     make([]byte, utf8.UTFMax),
		writeString: sw,
		writeByte:   bw,
		writeRune:   rw,
	}
}

// ModernizeString 返回一个实现了所有接口的超级写入器
func ModernizeString(sw io.StringWriter) Writer {
	if fw, ok := sw.(Writer); ok {
		return fw
	}
	w, _ := sw.(io.Writer)
	bw, _ := sw.(io.ByteWriter)
	rw, _ := sw.(RuneWriter)
	return &string_bridge{
		StringWriter: sw,
		runeBuf:      make([]byte, utf8.UTFMax),
		write:        w,
		writeByte:    bw,
		writeRune:    rw,
	}
}

// ToStringWriter 将 io.Writer 转换为 io.StringWriter，如果已经是 io.StringWriter 则直接返回
func ToStringWriter(w io.Writer) io.StringWriter {
	if sw, ok := w.(io.StringWriter); ok {
		return sw
	}
	return &writer_string_writer{w}
}
