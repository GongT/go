package sourcecode

import (
	"go/parser"

	"github.com/gongt/go/x/sourcecode/internal/ast_reader"
	"github.com/gongt/go/x/sourcecode/internal/go_mod"
	"github.com/gongt/go/x/sourcecode/internal/package_reader"
	"github.com/gongt/go/x/system/fpath"
)

// package_reader -----------------------------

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

func ReuseGoMod(rdr PackageReader, modFile GoModFile) {
	package_reader.ReuseGoMod(rdr, modFile)
}

// go mod -------------------------------------

type GoModFile = *go_mod.GoModFile

// FindGoMod 在指定路径及其父目录中查找 go.mod 文件并返回 GoModFile 实例。
func FindGoMod[T fpath.PathLike](fromPath T) (GoModFile, error) {
	return go_mod.FindGoMod(fromPath)
}

// OpenGoMod 打开指定路径的 go.mod 文件并返回 GoModFile 实例。
func OpenGoMod[T fpath.PathLike](goModFile T) GoModFile {
	return go_mod.OpenGoMod(goModFile)
}

// utils --------------------------------------

type FileInfo = ast_reader.FileInfo
type PackageInfo = ast_reader.PackageInfo
