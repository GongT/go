package collection

import (
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/assert"
)

func Test_Intersect(t *testing.T) {
	defer mytest.StartTesting(t)()

	a := []int{1, 3, 2, 3, 4, 5, 6}
	b := []int{1, 2, 3, 6}
	a = IntersectInplace(a, b)

	assert.Equal(t, []int{1, 3, 2, 6}, a)
}
