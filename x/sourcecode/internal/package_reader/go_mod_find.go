package package_reader

import (
	"github.com/gongt/go/x/errors"
	"github.com/gongt/go/x/system/fsys"
	fpath "github.com/gongt/go/x/system/path"
)

func FindGoMod[T fpath.PathLike](fromPath T) (*GoModFile, error) {
	found, _ := fsys.FindUpUntilEntry(fromPath, "go.mod", ".git")
	if found.Base().Name() != "go.mod" {
		return nil, errors.NewAnonymous("无法找到go.mod文件").WithDetails("path", fromPath)
	}

	return OpenGoMod(found), nil
}

func OpenGoMod[T fpath.PathLike](goModFile T) *GoModFile {
	return &GoModFile{
		modFile: *fpath.ToImmutable(goModFile),
	}
}
