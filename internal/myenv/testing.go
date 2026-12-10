package myenv

import (
	"io"
	"log"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func RedirectDebugOutput(output io.Writer) {
	if !testing.Testing() {
		panic("RedirectDebugOutput仅用于go test测试")
	}
	log.SetOutput(output)
}

func RedirectDebugTesting(t testing.TB) *Tester {
	if !testing.Testing() {
		panic("RedirectDebugTesting仅用于go test测试")
	}
	RedirectDebugOutput(t.Output())
	return &Tester{TB: t}
}

func T(t testing.TB) *Tester {
	return RedirectDebugTesting(t)
}

type Tester struct {
	testing.TB
}

// Must 检查错误，如果有错误则终止测试。无错误则返回值
// 示例：
//
//	func SomeFunction() (int, error) {
//		return 42, nil
//	}
//	value := tester.Must(SomeFunction())
//	assert.Equal(t, 123, value)
func (tester *Tester) Must[T any](value T, err error) T {
	require.NoError(tester.TB, err)
	return value
}

var rememberedTestingAssetsDir string

func TestingAssetsDir() string {
	if rememberedTestingAssetsDir != "" {
		return rememberedTestingAssetsDir
	}

	if !testing.Testing() {
		panic("TestingAssetsDir仅用于go test测试")
	}

	me, _ := CurrentFileLine()

	rememberedTestingAssetsDir = filepath.Join(filepath.Dir(me), "../../assets")
	return rememberedTestingAssetsDir
}
