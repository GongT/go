package filter

import (
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/require"
)

func TestIndentFilterString(t *testing.T) {
	defer mytest.StartTesting(t)()
	var data string
	var err error

	i := NewIndentFilter("ab")

	p := i.Push("cd")

	data, err = i.FilterString("hello")
	require.NoError(t, err)
	require.Equal(t, "cdhello", data)

	p.Pop()

	data, err = i.FilterString("hi")
	require.NoError(t, err)
	require.Equal(t, "hi", data)
}

func TestIndentFilterLevel(t *testing.T) {
	defer mytest.StartTesting(t)()
	var data string
	var err error

	i := NewIndentFilter("ab")

	deferFn := i.Increase()

	data, err = i.FilterString("hello")
	require.NoError(t, err)
	require.Equal(t, "abhello", data)

	deferFn()

	data, err = i.FilterString("hi")
	require.NoError(t, err)
	require.Equal(t, "hi", data)
}
