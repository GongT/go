package sourcecode

import (
	"go/parser"

	"github.com/gongt/go/x/sourcecode/internal/ast_reader"
	"github.com/gongt/go/x/sourcecode/internal/package_reader"
	fpath "github.com/gongt/go/x/system/path"
)

type Mode = parser.Mode
type PackageReader = *package_reader.PackageReader

func NewPackageReader[T fpath.PathLike](dirPath T) (PackageReader, error) {
	r, err := package_reader.NewPackageReader(dirPath)
	if err != nil {
		return nil, err
	}
	r.Recursive = true
	return r, nil
}

// Deprecated: 不应该再分开用
func ReuseGoMod(rdr PackageReader, modFile GoModFile) {
	package_reader.ReuseGoMod(rdr, modFile)
}

type GoModFile = *package_reader.GoModFile

// FindGoMod 在指定路径及其父目录中查找 go.mod 文件并返回 GoModFile 实例。
func FindGoMod[T fpath.PathLike](fromPath T) (GoModFile, error) {
	return package_reader.FindGoMod(fromPath)
}

// OpenGoMod 打开指定路径的 go.mod 文件并返回 GoModFile 实例。
func OpenGoMod[T fpath.PathLike](goModFile T) GoModFile {
	return package_reader.OpenGoMod(goModFile)
}

// utils --------------------------------------

type FileInfo = ast_reader.FileInfo
type PackageInfo = ast_reader.PackageInfo

type SingleAstFile = ast_reader.SingleAstFile

func ParseSingleSyntax[T fpath.PathLike](file T) (SingleAstFile, error) {
	return ast_reader.ParseSingleSyntax(file)
}
