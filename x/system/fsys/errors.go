package fsys

import (
	"fmt"
	"os"

	"github.com/gongt/go/x/errors"
	"github.com/gongt/go/x/system/fpath"
)

var ErrFileSystem = errors.NewTemplate("文件系统操作错误 (%s)")

func NewFileSystemError[T fpath.PathLike](op string, file T) errors.Error {
	return ErrFileSystem.New(op, file).WithDetails("path", file)
}

func WrapFileSystemError[T fpath.PathLike](err error, file T) errors.Error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*os.PathError); ok {
		return ErrFileSystem.Extend(e, e.Op).WithDetails("path", e.Path)
	}
	return ErrFileSystem.Extend(err, "非文件操作").WithDetails("path", file)
}

func WrapFileSystemErrorM[T fpath.PathLike](err error, message string, file T) errors.Error {
	if e, ok := err.(*os.PathError); ok {
		return ErrFileSystem.Extend(e, fmt.Sprintf("%s: %s", e.Op, message)).WithDetails("path", e.Path)
	} else {
		return ErrFileSystem.Extend(err, message).WithDetails("path", file)
	}
}
