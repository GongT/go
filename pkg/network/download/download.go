package download

import (
	"context"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/gongt/go/pkg/errors"
	"github.com/gongt/go/pkg/fsys"
	"github.com/gongt/go/pkg/fsys/fpath"
)

type ProgressInfo struct {
	Message string

	Total    int64 // 总字节数，注意可能为-1，表示服务器未返回Content-Length
	Received int64 // 已接收的字节数

	isCompleted bool // 最后会被设置为true，表示下载完成，在此之前 Total==Received 也不一定表示完成
}

type DownloadFile struct {
	Url        string
	Output     *fpath.IPath
	Etag       string
	LastModify int64 // 秒

	busy     bool
	progress chan ProgressInfo
}

// NewDownloadFile 创建一个新的下载任务
//   - url: 下载链接
//   - output: 下载文件的输出路径
//
// 返回值: 下载任务对象
//
// 异步单线程，支持断点续传
func NewDownloadFile(url string, output *fpath.IPath) *DownloadFile {
	return &DownloadFile{
		Url:      url,
		Output:   output,
		progress: make(chan ProgressInfo),
	}
}

func (d *DownloadFile) assertNotBusy() {
	if d.busy {
		panic(errors.)
	}
}


func (d *DownloadFile) Download(ctx context.Context) (chan<- ProgressInfo, error) {
	ok, err := fsys.IsFileNormal(d.Output)
	if err != nil {
		return nil, fsys.WrapFileSystemErrorM(err, "stat", d.Output)
	} else if ok { // 已经下载过
		return nil, nil
	}
	if err := fsys.EnsureDirExists(d.Output.Parent()); err != nil {
		return nil, err
	}

	tempFile := d.Output.Raw() + ".tmp"

	req, err := http.NewRequest("GET", d.Url, nil)
	req.Method = "GET"
	if err != nil {
		return err
	}
	if err := d.applyRequest(req); err != nil {
		return err
	}

	// TODO: 以后需要考虑如何实现代理配置，当前暂时用go默认的
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 返回
	if resp.StatusCode != http.StatusOK {
		return errors.NewAnonymous("HTTP返回码%d", resp.StatusCode)
	}
	d.Etag = resp.Header.Get("ETag")
	if lastModified := resp.Header.Get("Last-Modified"); lastModified != "" {
		if t, err := time.Parse(http.TimeFormat, lastModified); err == nil {
			d.LastModify = t.Unix()
		}
	}

	if err := receiveBody(resp.Body, tempFile); err != nil {
		return err
	}
	if err := os.Rename(tempFile, d.Output.Raw()); err != nil {
		return fsys.WrapFileSystemErrorM(err, "重命名文件", tempFile)
	}

	return nil
}

func (d *DownloadFile) Check(ctx context.Context) error {
	exists, err := fsys.EnsureNormalFile(d.Output, true)
	if err != nil {
		return fsys.WrapFileSystemErrorM(err, "stat", d.Output)
	} else if exists != nil {
		if d.LastModify == 0 {
			d.LastModify = time.Now().Unix()
		}
		exists.Size()
	}
	return nil
}

func (d *DownloadFile) applyRequest(req *http.Request) error {
	// 添加if-none-match和if-modified-since头
	if d.Etag != "" {
		req.Header.Set("If-None-Match", d.Etag)
	}
	if d.LastModify != 0 {
		req.Header.Set("If-Modified-Since", time.Unix(d.LastModify, 0).Format(http.TimeFormat))
	}
	return nil
}

func receiveBody(body io.Reader, outFile string) error {
	if out, err := os.Create(outFile); err == nil {
		defer out.Close()
		if _, err := io.Copy(out, body); err != nil {
			return fsys.WrapFileSystemErrorM(err, "写入数据流", outFile)
		}
	} else {
		return fsys.WrapFileSystemErrorM(err, "创建文件", outFile)
	}
	return nil
}
