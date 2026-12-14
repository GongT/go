package internal

import (
	"os"
	"strings"
	"testing"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/tools/codegen"
	"github.com/gongt/go/x/errors/errfmt"
	"github.com/gongt/go/x/logger"
	"github.com/gongt/go/x/system/fpath"
	"github.com/stretchr/testify/require"
)

func Test_ParseFiles(t *testing.T) {
	myenv.RedirectDebugTesting(t)

	me := myenv.TestingAssetsDir()

	f := fpath.New(me).Join("exports/internal")
	errfmt.NoError(t, f.RealpathExisting())
	logger.Infof("输入: %s", f.Raw())

	buff, err := ParseFiles(codegen.TestingEnvironment(t), f.Immutable())

	errfmt.NoError(t, err)

	buff.Heading().WriteString("// SOME HEADING TEXT")
	buff.SetPackageName("test_pkg")

	expectFile := f.Immutable().Join("../output.go").Raw()
	content, err := os.ReadFile(expectFile)
	errfmt.NoError(t, err)

	defer func() {
		if t.Failed() {
			debugFile := f.Immutable().Join("../.debug.go")
			logger.Infof("测试失败，调试文件: %s", debugFile)
			os.WriteFile(debugFile.Raw(), buff.Bytes(), 0644)
		}
	}()

	require.NoError(t, buff.CheckSyntax())
	require.Equal(t, strings.TrimSpace(string(content)), strings.TrimSpace(buff.String()))
}
