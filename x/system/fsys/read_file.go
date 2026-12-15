package fsys

import (
	"os"

	"github.com/gongt/go/internal/errors"
	"github.com/gongt/go/x/system/fpath"
)

// ReadFileOrEmpty 如果文件存在则读取文件内容，否则返回空字节
//
// 拒绝读取非普通文件（但可以读取符号链接指向的普通文件）
func ReadFileOrEmpty[T fpath.PathLike](ipath T) ([]byte, error) {
	path := fpath.ToString(ipath)
	if stat, err := os.Stat(path); err != nil || stat.IsDir() {
		if os.IsNotExist(err) {
			// 允许不存在
			return nil, nil
		} else {
			return nil, errors.NewAnonymous("读取的文件不是普通文件").WithDetails("path", path)
		}
	} else if stat.Mode().IsRegular() {
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				// 允许不存在
				return nil, nil
			}
			return nil, errors.Extend(err, "无法读取输入文件").WithDetails("path", path)
		}
		return data, nil
	} else {
		return nil, errors.NewAnonymous("读取的文件不是普通文件").WithDetails("path", path)
	}
}

// IsEntityExists 判断文件（夹）是否存在
func IsEntityExists[T fpath.PathLike](ipath T) bool {
	path := fpath.ToString(ipath)
	if _, err := os.Stat(path); err != nil {
		return false
	}
	return true
}

// IsEntityExistsL 判断文件（夹）是否存在（使用 Lstat）
func IsEntityExistsL[T fpath.PathLike](ipath T) bool {
	path := fpath.ToString(ipath)
	if _, err := os.Lstat(path); err != nil {
		if os.IsNotExist(err) {
			return false
		} else {
			panic(errors.Extend(err, "文件系统错误").WithDetails("path", path))
		}
	}
	return true
}

// IsFileNormalL 判断文件是否是普通文件（非目录、非设备、非套接字、非符号链接等）
func IsFileNormalL[T fpath.PathLike](ipath T) (bool, error) {
	path := fpath.ToString(ipath)
	if stat, err := os.Lstat(path); err != nil {
		return false, err
	} else {
		return stat.Mode().IsRegular(), nil
	}
}

// IsFileNormal 判断文件是否是普通文件（非目录、非设备、非套接字等）
//
// 如果是符号链接，则判断符号链接指向的文件是否是普通文件
func IsFileNormal[T fpath.PathLike](ipath T) (bool, error) {
	path := fpath.ToString(ipath)
	if stat, err := os.Stat(path); err != nil {
		return false, err
	} else {
		return stat.Mode().IsRegular(), nil
	}
}
