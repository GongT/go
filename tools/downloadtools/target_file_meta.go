package downloadtools

import (
	"encoding/json/v2"
	"os"

	stacktrace "github.com/gongt/go/internal/std/stacktrace"
	"github.com/gongt/go/x/errors"
	"github.com/gongt/go/x/system/path"
	"github.com/gongt/go/x/system/fsys"
)

type MetaHolder interface {
	Get() *DownloadMetadata
	Read() error
	Save() error
}

type fileMetaHolder struct {
	metafile string
	Metadata DownloadMetadata
}

func newFileMeta(file *fpath.IPath) *fileMetaHolder {
	return &fileMetaHolder{
		metafile: file.Dir().Join(fpath.NewFile(file.Base().Name + ".meta.json")).Raw(),
	}
}

func (f *fileMetaHolder) Read() error {
	f.Metadata = DownloadMetadata{TotalBytes: -1}

	if ss, err := fsys.EnsureNormalFile(f.metafile, true, false, true); err != nil {
		return err
	} else if ss != nil {
		if data, err := os.ReadFile(f.metafile); err != nil {
			return err
		} else if data != nil {
			if err = json.Unmarshal(data, &f.Metadata); err != nil {
				return errors.Extend(err, "解析下载元数据失败，路径=%s", f.metafile)
			}
		}
	}

	return nil
}

func (f *fileMetaHolder) Get() *DownloadMetadata {
	return &f.Metadata
}

func (f *fileMetaHolder) Save() error {
	if f.Metadata.ETag == "" && f.Metadata.LastModified <= 0 {
		return removeFile(f.metafile)
	}

	data, err := json.Marshal(&f.Metadata)
	if err != nil {
		return stacktrace.EnsureTrace(err)
	}

	err = os.WriteFile(f.metafile, data, 0644)
	if err != nil {
		return fsys.WrapFileSystemError(err, f.metafile)
	}
	return nil
}
