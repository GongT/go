package builder

import (
	"bytes"
	"io"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/require"
)

func constBytes() *bytes.Buffer {
	return bytes.NewBufferString("嘻嘻嘻")
}

type testWriter struct {
	buf bytes.Buffer
}

func (w *testWriter) Write(p []byte) (int, error) {
	return w.buf.Write(p)
}

type testStringWriter struct {
	buf bytes.Buffer
}

func (w *testStringWriter) WriteString(s string) (int, error) {
	return w.buf.WriteString(s)
}

func TestWrapWrite(t *testing.T) {
	defer mytest.StartTesting(t)()

	pb := testWriter{}

	wrap := Modernize(&pb)

	wrap.WriteString("哈哈")
	wrap.WriteRune('哈')

	require.Equal(t, "哈哈哈", pb.buf.String())

	s, e := io.Copy(wrap, constBytes())
	require.NoError(t, e)
	require.Greater(t, s, int64(0))
	require.Equal(t, "哈哈哈嘻嘻嘻", pb.buf.String())
}

func TestWrapWriteString(t *testing.T) {
	defer mytest.StartTesting(t)()

	pb := testStringWriter{}

	wrap := ModernizeString(&pb)

	wrap.WriteString("哈哈")
	wrap.WriteRune('哈')

	require.Equal(t, "哈哈哈", pb.buf.String())

	s, e := io.Copy(wrap, constBytes())
	require.NoError(t, e)
	require.Greater(t, s, int64(0))
	require.Equal(t, "哈哈哈嘻嘻嘻", pb.buf.String())
}
