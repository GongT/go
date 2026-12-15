package strtools

import (
	"slices"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/assert"
)

func TestSplitDot(t *testing.T) {
	defer mytest.StartTesting(t)()

	str := "a.b..c...d.e"

	r := slices.Collect(SplitSingle(str, '.'))

	assert.Equal(t, []string{"a", "b..c...d", "e"}, r)
}
