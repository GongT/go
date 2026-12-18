package colors

import (
	"bytes"
	"io"

	"github.com/gongt/go/internal/myenv"
)

func (s *Style) Wrap(input string) string {
	sb := &bytes.Buffer{}

	myenv.Must1(s.BytesTo(sb, true))
	myenv.Must1(sb.WriteString(input))
	myenv.Must1(s.CloseTo(sb, true))

	return sb.String()
}

func (s *Style) BytesTo(bs io.Writer, sci bool) (n int, err error) {
	if s.open_buff == nil {
		s.makeBuffers()
	}
	var wn int
	if sci {
		wn, err = bs.Write([]byte("\x1b["))
		if err != nil {
			return n, err
		}
		n += wn
	}
	wn, err = bs.Write(s.open_buff)
	if err != nil {
		return n, err
	}
	n += wn
	if sci {
		wn, err = bs.Write([]byte("m"))
		if err != nil {
			return n, err
		}
		n += wn
	}
	return n, nil
}

func (s *Style) CloseTo(bs io.Writer, sci bool) (n int, err error) {
	if s.close_buff == nil {
		s.makeBuffers()
	}
	var wn int
	if sci {
		wn, err = bs.Write([]byte("\x1b["))
		if err != nil {
			return n, err
		}
		n += wn
	}
	wn, err = bs.Write(s.close_buff)
	if err != nil {
		return n, err
	}
	n += wn
	if sci {
		wn, err = bs.Write([]byte("m"))
		if err != nil {
			return n, err
		}
		n += wn
	}
	return n, nil
}
