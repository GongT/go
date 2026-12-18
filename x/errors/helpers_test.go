package errors

import (
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/stretchr/testify/require"
)

func TestErrorHelperNil(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 空错误上的每个方法都应安全调用；迭代器需要实际遍历才能执行。
	self := With(nil)
	cases := []struct {
		name string
		call func()
	}{
		{"Is", func() { self.Is(nil) }},
		{"As", func() { self.As(new(error)) }},
		{"IsType", func() { self.IsType[error](nil) }},
		{"AsType", func() { self.AsType[error](nil) }},
		{"IsSeparatable", func() { self.IsSeparatable() }},
		{"Separate", func() { self.Separate() }},
		{"IterTrunk", func() {
			for range self.IterTrunk() {
			}
		}},
		{"IterTree", func() {
			for range self.IterTree() {
			}
		}},
		{"GetCode", func() { self.GetCode() }},
		{"IterEveryDetail", func() {
			for range self.IterEveryDetail() {
			}
		}},
		{"IterTrunkDetail", func() {
			for range self.IterTrunkDetail() {
			}
		}},
		{"IterReasonChain", func() {
			for range self.IterReasonChain() {
			}
		}},
		{"GetReason", func() { self.GetReason() }},
		{"RootReason", func() { self.RootReason() }},
		{"FindStackTrace", func() { self.FindStackTrace().StackTrace() }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.NotPanics(t, tc.call)
		})
	}
}
