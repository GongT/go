package fio

import (
	"os"

	"github.com/gongt/go/x/system/fsys"
)

// StatExists [os.Stat] 如果文件不存在，返回 (nil, nil)
func StatExists(path string) (os.FileInfo, error) {
	stat, err := os.Stat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	return stat, fsys.WrapFileSystemError(err, path)
}

// LstatExists [os.Lstat] 如果文件不存在，返回 (nil, nil)
func LstatExists(path string) (os.FileInfo, error) {
	stat, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	return stat, fsys.WrapFileSystemError(err, path)
}

// ReadFileExists [os.ReadFile] 如果文件不存在，返回 (nil, nil)
func ReadFileExists(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	return data, fsys.WrapFileSystemError(err, path)
}
