package downloadtools

import (
	"io"
	"os"

	"github.com/gongt/go/internal/errors"
	"github.com/gongt/go/x/system/fpath"
	"github.com/gongt/go/x/system/fsys"
)

var _ Target = (*fileTarget)(nil)

type fileTarget struct {
	path       *fpath.IPath
	temp       *fpath.IPath
	metaholder MetaHolder
	completed  bool
	tempFile   *os.File
}

func File[T fpath.PathLike](path T) *fileTarget {
	p := fpath.ToImmutable(path)
	return FileManual(p, newFileMeta(p))
}

func FileManual[T fpath.PathLike](path T, meta MetaHolder) *fileTarget {
	p := fpath.ToImmutable(path)
	return &fileTarget{
		path:       p,
		temp:       p.Dir().Join(fpath.NewFile("." + p.Base().Name + ".downloading")),
		metaholder: meta,
	}
}

func (f *fileTarget) Initialize() error {
	if err := f.metaholder.Read(); err != nil {
		return errors.Extend(err, "读取下载元数据失败")
	}
	for _, p := range []*fpath.IPath{f.path, f.temp} {
		if _, err := fsys.EnsureNormalFile(p, true, false, true); err != nil {
			return err
		}
	}
	stat, err := os.Stat(f.path.Raw())
	if err != nil && !os.IsNotExist(err) {
		return errors.Extend(err, "读取下载文件状态失败")
	}
	f.completed = stat != nil
	if stat == nil {
		stat, err = os.Stat(f.temp.Raw())
		if err != nil && !os.IsNotExist(err) {
			return errors.Extend(err, "读取部分下载文件状态失败")
		}
	}
	f.GetMetadata().Offset = 0
	if stat != nil {
		f.GetMetadata().Offset = stat.Size()
	}
	return nil
}

func (f *fileTarget) Reset() error {
	return f.clear(true)
}

func (f *fileTarget) clear(andResult bool) error {
	var closeErr error
	if f.tempFile != nil {
		closeErr = f.tempFile.Close()
		f.tempFile = nil
	}
	tempErr := removeFile(f.temp.Raw())
	var resultErr error
	if andResult {
		resultErr = removeFile(f.path.Raw())
		f.completed = false
	}
	*f.GetMetadata() = DownloadMetadata{TotalBytes: -1}
	metaErr := f.metaholder.Save()
	return errors.Join(closeErr, tempErr, resultErr, metaErr)
}

func removeFile(path string) error {
	err := os.Remove(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return errors.Extend(err, "删除下载文件失败，路径=%s", path)
	}
	return nil
}

func (f *fileTarget) Done(downloadErr error) error {
	var closeErr error
	if f.tempFile != nil {
		closeErr = f.tempFile.Close()
		f.tempFile = nil
	}
	if downloadErr != nil || closeErr != nil || f.completed {
		return errors.Join(closeErr, f.metaholder.Save())
	}
	if err := f.metaholder.Save(); err != nil {
		return errors.Extend(err, "保存下载元数据失败")
	}
	if err := os.Rename(f.temp.Raw(), f.path.Raw()); err != nil {
		return errors.Extend(err, "完成下载文件重命名失败")
	}
	f.completed = true
	return nil
}

func (f *fileTarget) SaveMetadata() error {
	return f.metaholder.Save()
}

func (f *fileTarget) GetMetadata() *DownloadMetadata {
	return f.metaholder.Get()
}

func (f *fileTarget) GetWriter() io.Writer {
	if f.tempFile == nil {
		var err error
		f.tempFile, err = os.OpenFile(f.temp.Raw(), os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return &failedWriterStruct{err: fsys.WrapFileSystemError(err, f.temp)}
		}
		if _, err := f.tempFile.Seek(f.GetMetadata().Offset, io.SeekStart); err != nil {
			return &failedWriterStruct{err: fsys.WrapFileSystemError(err, f.temp)}
		}
	}
	return f.tempFile
}

type failedWriterStruct struct {
	err error
}

func (f *failedWriterStruct) Write(p []byte) (int, error) {
	return 0, f.err
}
