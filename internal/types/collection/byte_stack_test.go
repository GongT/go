package collection_test

import (
	"testing"

	"github.com/goforj/godump"
	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/gongt/go/internal/types/collection"
	"github.com/stretchr/testify/require"
)

func TestBytesStack(t *testing.T) {
	defer mytest.StartTesting(t)()

	s := collection.NewBytesStack(
		collection.Prefix([]byte("prefix")),
		collection.Seperator([]byte(",")),
	)
	s.Push([]byte("a"))
	s.Push([]byte("b"))
	s.Push([]byte("c"))

	godump.Dump(s)
	require.Equal(t, "prefix,a,b,c,", s.SafeView().String())
	require.Equal(t, "prefix,a,b,c,", s.View().String())

	require.Equal(t, "c", string(s.View().Peek()))
	require.Equal(t, 3, s.Len())

	require.Equal(t, "c", string(s.Pop()))
	require.Equal(t, 2, s.Len())

	require.Equal(t, "prefix,a,b,", s.SafeView().String())
}
