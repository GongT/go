package tests

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNill(t *testing.T) {
	var n []string = nil
	m := []string{}
	require.Nil(t, append(n, m...))
}
