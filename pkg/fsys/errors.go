package fsys

import (
	"fmt"
	"os"

	"github.com/gongt/go/pkg/errors"
	"github.com/gongt/go/pkg/fsys/fpath"
)

var ErrFileSystem = errors.NewTemplate("文件系统操作错误 (%s)")

func NewFileSystemError[T fpath.PathLike](op string, file T) errors.EE {
	return ErrFileSystem.New(op, file).WithDetails("path", file)
}

func WrapFileSystemError[T fpath.PathLike](err error, file T) errors.EE {
	if e, ok := err.(*os.PathError); ok {
		return ErrFileSystem.Wrap(e, e.Op, e.Path).WithDetails("path", e.Path)
	}
	return ErrFileSystem.New(err, file).WithDetails("path", file)
}

func WrapFileSystemErrorM[T fpath.PathLike](err error, message string, file T) errors.EE {
	if e, ok := err.(*os.PathError); ok {
		return errors.ExtendWith(e, ErrFileSystem, fmt.Sprintf("%s: %s", e.Op, message)).WithDetails("path", e.Path)
	} else {
		return errors.ExtendWith(err, ErrFileSystem, message).WithDetails("path", file)
	}
}
