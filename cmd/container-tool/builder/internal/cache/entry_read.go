package cache

import (
	"os"
	"time"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/x/system/fpath"
	"github.com/gongt/go/x/system/fsys"
)

type cacheEntryReader struct {
	entry  *cacheEntry
	parent *storeParent

	checked bool
}

// Ensure 确保缓存条目存在，并且类型符合预期
// 返回值为 (是否存在, 错误)
func (r *cacheEntryReader) Ensure() (bool, error) {
	p := r.PathOf()
	if r.parent.Ensure == EnsureNone {
		return fsys.IsEntityExists(p), nil
	}

	if stat, err := os.Lstat(p.Raw()); err != nil {
		if !os.IsNotExist(err) {
			return false, fsys.WrapFileSystemError(err, p)
		}
		// 目标不存在
	} else if (stat.Mode() & os.ModeSymlink) != 0 {
		// 目标是符号链接，直接删除
		if err := os.Remove(p.Raw()); err != nil {
			return false, fsys.WrapFileSystemError(err, p)
		}
	} else {
		// 目标存在，判断类型是否相符
		switch r.parent.Ensure {
		case EnsureDir:
			if stat.Mode().IsRegular() { // 期望是目录，实际是文件
				if err := os.Remove(p.Raw()); err != nil {
					return false, fsys.WrapFileSystemError(err, p)
				}
			} else if stat.Mode().IsDir() { // 期望是目录，实际也是目录
				return true, nil
			} else {
				return false, fsys.NewFileSystemError("拒绝操作特殊文件", p)
			}
		case EnsureFile:
			if stat.Mode().IsDir() { // 期望是文件，实际是目录
				if err := os.RemoveAll(p.Raw()); err != nil {
					return false, fsys.WrapFileSystemError(err, p)
				}
			} else if stat.Mode().IsRegular() { // 期望是文件，实际也是文件
				return true, nil
			} else {
				return false, fsys.NewFileSystemError("拒绝操作特殊文件", p)
			}
		}
	}

	switch r.parent.Ensure {
	case EnsureDir:
		return false, fsys.EnsureDirExists(p)
	case EnsureFile:
		return false, nil // 文件不需要操作
	default:
		myenv.NotImplemented()
		return false, nil
	}
}

// Check 检查缓存是否还有效，并且缓存目标确实存在
func (r *cacheEntryReader) Check() (bool, error) {
	if !r.checked {
		if exists, err := r.Ensure(); err != nil || !exists {
			if r.entry != nil {
				r.entry.Reset()
			}
			return false, err
		}
		r.checked = true
	}

	if r.entry == nil {
		return false, nil
	}
	return r.entry.Update+r.parent.Expires >= time.Now().Unix(), nil
}

// PathOf 返回缓存条目的路径
func (r *cacheEntryReader) PathOf() *fpath.IPath {
	if r.entry == nil {
		return r.parent.BasePath.Join(r.entry.Key)
	}
	return r.parent.BasePath.Join(r.entry.Key)
}
