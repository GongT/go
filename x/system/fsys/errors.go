package fsys

import (
	"fmt"
	"os"

	"github.com/gongt/go/internal/errors"
	"github.com/gongt/go/x/system/fpath"
)

var ErrFileSystem = errors.NewTemplate("文件系统操作错误 (%s)")

func NewFileSystemError[T fpath.PathLike](op string, file T) errors.EE {
	return ErrFileSystem.New(op, file).WithDetails("path", file)
}

func WrapFileSystemError[T fpath.PathLike](err error, file T) errors.EE {
	if err == nil {
		return nil
	}
	if e, ok := err.(*os.PathError); ok {
		return errors.ExtendWith(e, ErrFileSystem, e.Op).WithDetails("path", e.Path)
	}
	return errors.ExtendWith(err, ErrFileSystem, "非文件操作").WithDetails("path", file)
}

func WrapFileSystemErrorM[T fpath.PathLike](err error, message string, file T) errors.EE {
	if e, ok := err.(*os.PathError); ok {
		return errors.ExtendWith(e, ErrFileSystem, fmt.Sprintf("%s: %s", e.Op, message)).WithDetails("path", e.Path)
	} else {
		return errors.ExtendWith(err, ErrFileSystem, message).WithDetails("path", file)
	}
}
