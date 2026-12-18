package filter

import (
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/require"
)

func TestNoCopy(t *testing.T) {
	defer mytest.StartTesting(t)()

	f := NewPrefixFilter("prefix:")

	r1, err := f.FilterString("line")
	require.NoError(t, err)
	require.Equal(t, "prefix:line", r1)

	r2, err := f.Filter([]byte("line2"))
	require.NoError(t, err)
	require.Equal(t, []byte("prefix:line2"), r2)

	danger, _ := f.Filter([]byte("line3"))
	require.Equal(t, []byte("prefix:line3"), danger)

	danger[0] = 'P'

	wrong, _ := f.Filter([]byte("line3"))
	require.Equal(t, []byte("Prefix:line3"), wrong)

}
