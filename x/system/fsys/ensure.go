package fsys

import (
	"os"
	"path/filepath"

	"github.com/gongt/go/x/system/fpath"
)

// EnsureDirExists 确保目录存在，如果不存在则创建
func EnsureDirExists[T fpath.PathLike](ipath T) error {
	path := fpath.ToString(ipath)
	err := os.MkdirAll(path, 0755)
	if err != nil {
		return WrapFileSystemErrorM(err, "创建目录", path)
	}
	return nil
}

// EnsureEmptyDir 确保目录存在且为空，如果不存在则创建，如果存在则清空，不会删除或修改目录自身
func EnsureEmptyDir[T fpath.PathLike](ipath T) error {
	path := fpath.ToString(ipath)
	if err := os.MkdirAll(path, 0755); err != nil {
		return WrapFileSystemErrorM(err, "创建目录", path)
	}

	dirEntries, err := os.ReadDir(path)
	if err != nil {
		return WrapFileSystemErrorM(err, "读取目录内容", path)
	}

	for _, entry := range dirEntries {
		entryPath := path + string(os.PathSeparator) + entry.Name()
		if err := os.RemoveAll(entryPath); err != nil {
			return WrapFileSystemErrorM(err, "删除", entryPath)
		}
	}

	return nil
}

// EnsureLinkTarget 确保符号链接linkPath存在且指向targetPath，如果不存在则创建
//   - linkPath: 链接文件的位置
//   - targetPath: 应指向的目标路径，可为相对路径，不做检查
//
// 如果已存在但不是符号链接，则返回错误
func EnsureLinkTarget[T1 fpath.PathLike, T2 fpath.PathLike](linkPath T1, targetPath T2) error {
	link := fpath.ToString(linkPath)
	target := fpath.ToString(targetPath)

	if stat, err := os.Lstat(link); err != nil {
		if os.IsNotExist(err) {
			// 链接不存在，创建
			if err := os.Symlink(target, link); err != nil {
				return WrapFileSystemErrorM(err, "创建符号链接", link)
			}
			return nil
		} else {
			return WrapFileSystemErrorM(err, "获取符号链接信息", link)
		}
	} else {
		if stat.Mode()&os.ModeSymlink == 0 {
			return NewFileSystemError("路径已存在但不是符号链接", link).WithDetails("mode", ModeName(stat.Mode()))
		}
		// 已存在且是符号链接，检查指向
		currentTarget, err := os.Readlink(link)
		if err != nil {
			return WrapFileSystemErrorM(err, "读取符号链接内容", link)
		}

		if currentTarget == target {
			// 链接指向正确
			return nil
		}

		if err := os.Remove(link); err != nil {
			return WrapFileSystemErrorM(err, "删除错误的符号链接", link)
		}
		if err := os.Symlink(target, link); err != nil {
			return WrapFileSystemErrorM(err, "创建符号链接", link)
		}

		return nil
	}
}

// EnsureFile 确保路径不存在或是普通文件，如果是目录或断开的符号链接则删除，特殊文件如socket则返回错误
//   - symlinkOk: 是否允许指向文件的符号链接
//   - deleteDir: 是否允许删除目录
//   - ensureParent: 是否确保父目录存在
//
// 返回值: 文件存在的话返回文件信息，否则返回nil，如果是符号链接，返回它指向的目标
func EnsureNormalFile[T fpath.PathLike](ipath T, symlinkOk, deleteDir, ensureParent bool) (os.FileInfo, error) {
	path := fpath.ToString(ipath)
	if stat, err := os.Lstat(path); err != nil {
		if os.IsNotExist(err) {
			// 文件不存在
			if ensureParent {
				if err := EnsureDirExists(filepath.Dir(path)); err != nil {
					return nil, err
				}
			}
			return nil, nil
		}
		return nil, WrapFileSystemErrorM(err, "lstat", path)
	} else if stat.Mode().IsRegular() {
		// 文件存在且是普通文件
		return stat, nil
	} else if stat.Mode()&os.ModeSymlink != 0 {
		if !symlinkOk {
			return nil, NewFileSystemError("操作目标不是普通文件", path)
		}
		if stat, err := os.Stat(path); err != nil {
			if !os.IsNotExist(err) {
				return nil, WrapFileSystemErrorM(err, "stat", path)
			}
			// 断开的符号链接
		} else if stat.Mode().IsRegular() {
			// 符号链接指向的是普通文件
			return stat, nil
		} else {
			// 符号链接指向的不是普通文件
		}

		if err := os.Remove(path); err != nil {
			return nil, WrapFileSystemErrorM(err, "删除", path)
		}
		return nil, nil
	} else if stat.IsDir() {
		if !deleteDir {
			return nil, NewFileSystemError("操作目标是目录", path)
		}
		if err := os.RemoveAll(path); err != nil {
			return nil, WrapFileSystemErrorM(err, "删除目录", path)
		}
		return nil, nil
	} else {
		return nil, NewFileSystemError("操作目标不是普通文件", path).WithDetails("mode", ModeName(stat.Mode()))
	}
}
