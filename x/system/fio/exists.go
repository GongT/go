package fio

import (
	"os"

	"github.com/gongt/go/x/system/fsys"
	fpath "github.com/gongt/go/x/system/path"
)

// StatExists [os.Stat] 如果文件不存在，返回 (nil, nil)
func StatExists[T fpath.PathLike](path T) (os.FileInfo, error) {
	stat, err := os.Stat(fpath.ToString(path))
	if os.IsNotExist(err) {
		return nil, nil
	}
	return stat, fsys.WrapFileSystemError(err, path)
}

// LstatExists [os.Lstat] 如果文件不存在，返回 (nil, nil)
func LstatExists[T fpath.PathLike](path T) (os.FileInfo, error) {
	stat, err := os.Lstat(fpath.ToString(path))
	if os.IsNotExist(err) {
		return nil, nil
	}
	return stat, fsys.WrapFileSystemError(err, path)
}

// ReadFileExists [os.ReadFile] 如果文件不存在，返回 (nil, nil)
func ReadFileExists[T fpath.PathLike](path T) ([]byte, error) {
	data, err := os.ReadFile(fpath.ToString(path))
	if os.IsNotExist(err) {
		return nil, nil
	}
	return data, fsys.WrapFileSystemError(err, path)
}
