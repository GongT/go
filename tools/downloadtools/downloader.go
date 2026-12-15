package downloadtools

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gongt/go/internal/errors"
)

type Target interface {
	GetMetadata() *DownloadMetadata
	GetWriter() io.Writer
	Initialize() error
	Done(error) error
	Reset() error
}

type downloader struct {
	busy            bool
	notify          chan Notify
	done            chan struct{}
	err             error
	input           any
	url             *url.URL
	target          Target
	outgoingHeaders http.Header
	ctx             context.Context
	metadata        *DownloadMetadata
}

type url_like interface {
	string | *url.URL
}

func Download[T url_like](sourceURL T, target Target) *downloader {
	return DownloadContext(context.Background(), sourceURL, target)
}

func DownloadContext[T url_like](ctx context.Context, sourceURL T, target Target) *downloader {
	return &downloader{
		ctx: ctx, input: sourceURL, target: target,
		notify: make(chan Notify, 1), done: make(chan struct{}),
		outgoingHeaders: make(http.Header),
	}
}

// Clear 清理下载目标
//   - andResult 表示是否同时清理已完成的文件，只在下载目标为文件时生效
func (d *downloader) Clear(andResult bool) error {
	if d.busy {
		select {
		case <-d.done:
		default:
			return errors.NewAnonymous("下载尚未结束，无法清理")
		}
	}
	if d.target == nil {
		return errors.NewAnonymous("下载目标不能为空")
	}
	if f, ok := d.target.(*fileTarget); ok {
		return f.clear(andResult)
	}
	return d.target.Reset()
}

// RequestHeader 返回用于下载请求的 HTTP 头部，必须在下载开始前修改，否则不生效
func (d *downloader) RequestHeader() http.Header {
	d.assertNotStarted()
	return d.outgoingHeaders
}

// Notifications 返回下载过程中的通知通道
func (d *downloader) Notifications() <-chan Notify {
	return d.notify
}

// Start 开始下载，返回一个通道用于等待下载完成
func (d *downloader) Start() <-chan struct{} {
	d.assertNotStarted()
	d.busy = true
	go func() {
		d.err = d.run()
		d.sendNotify(true, d.err)
		close(d.notify)
		close(d.done)
	}()
	return d.done
}

// Wait 等待下载完成并返回错误
func (d *downloader) Wait() error {
	if !d.busy {
		return errors.NewAnonymous("下载尚未开始")
	}
	<-d.done
	return d.err
}

func (d *downloader) assertNotStarted() {
	if d.busy {
		panic("下载已经开始过")
	}
}

func (d *downloader) run() error {
	var err error
	switch v := d.input.(type) {
	case string:
		d.url, err = url.Parse(v)
	case *url.URL:
		if v == nil {
			return errors.NewAnonymous("下载地址不能为空")
		}
		d.url = v.Clone()
	}
	if err != nil {
		return errors.Extend(err, "解析下载地址失败")
	}
	if d.url == nil || (d.url.Scheme != "http" && d.url.Scheme != "https") || d.url.Host == "" {
		return errors.NewAnonymous("下载地址必须是有效的 HTTP 或 HTTPS 地址")
	}
	if d.target == nil {
		return errors.NewAnonymous("下载目标不能为空")
	}
	if err = d.target.Initialize(); err != nil {
		return errors.Extend(err, "初始化下载目标失败")
	}
	d.metadata = d.target.GetMetadata()
	if d.metadata == nil {
		err := errors.NewAnonymous("下载目标未提供元数据")
		return errors.Join(err, d.target.Done(err))
	}

	err = d.download()
	return errors.Join(err, d.target.Done(err))
}

func (d *downloader) download() error {
	m := d.metadata
	completed := false
	if f, ok := d.target.(*fileTarget); ok {
		completed = f.completed
	}
	valid := m.ETag != "" || m.LastModified > 0
	resume := !completed && m.Offset > 0 && valid
	if valid && (completed || resume) {
		resp, err := d.request(http.MethodHead, completed, resume)
		if err != nil {
			return err
		}
		closeErr := resp.Body.Close()
		if closeErr != nil {
			return errors.Extend(closeErr, "关闭预检响应失败")
		}
		switch {
		case completed && resp.StatusCode == http.StatusNotModified:
			return nil
		case resume && resp.StatusCode == http.StatusPartialContent:
			if _, err := contentRange(resp, m.Offset); err != nil {
				return err
			}
		case resp.StatusCode == http.StatusOK:
			resume = false
		default:
			return responseError(resp)
		}
	}
	if !resume {
		if err := d.target.Reset(); err != nil {
			return errors.Extend(err, "重置下载目标失败")
		}
		d.metadata = d.target.GetMetadata()
		m = d.metadata
	}
	resp, err := d.request(http.MethodGet, false, resume)
	if err != nil {
		return err
	}
	err = d.receive(resp, resume)
	return errors.Join(err, resp.Body.Close())
}

func (d *downloader) receive(resp *http.Response, resume bool) error {
	m := d.metadata
	if resume && resp.StatusCode == http.StatusOK {
		if err := d.target.Reset(); err != nil {
			return errors.Extend(err, "服务器不支持续传，重置下载目标失败")
		}
		d.metadata = d.target.GetMetadata()
		m = d.metadata
		resume = false
	}
	if resume {
		if resp.StatusCode != http.StatusPartialContent {
			return responseError(resp)
		}
		total, err := contentRange(resp, m.Offset)
		if err != nil {
			return err
		}
		etag, lastModified := m.ETag, m.LastModified
		m.ParseResponse(resp.Header)
		if m.ETag == "" {
			m.ETag = etag
		}
		if m.LastModified == 0 {
			m.LastModified = lastModified
		}
		m.TotalBytes = total
	} else {
		if resp.StatusCode != http.StatusOK {
			return responseError(resp)
		}
		m.ParseResponse(resp.Header)
	}
	if saver, ok := d.target.(interface{ SaveMetadata() error }); ok {
		if err := saver.SaveMetadata(); err != nil {
			return errors.Extend(err, "保存下载元数据失败")
		}
	}
	_, err := io.Copy(&progressWriter{writer: d.target.GetWriter(), downloader: d}, resp.Body)
	if err != nil {
		return errors.Extend(err, "下载响应内容失败")
	}
	if m.TotalBytes >= 0 && m.Offset != m.TotalBytes {
		return errors.NewAnonymous("下载内容长度不匹配：已下载 %d，总长度 %d", m.Offset, m.TotalBytes)
	}
	return nil
}

func (d *downloader) request(method string, cache, resume bool) (*http.Response, error) {
	req, err := http.NewRequestWithContext(d.ctx, method, d.url.String(), nil)
	if err != nil {
		return nil, errors.Extend(err, "创建下载请求失败")
	}
	req.Header = d.outgoingHeaders.Clone()
	if req.Header.Get("Accept-Encoding") == "" {
		req.Header.Set("Accept-Encoding", "identity")
	}
	for _, name := range []string{"If-None-Match", "If-Modified-Since", "If-Range", "Range"} {
		req.Header.Del(name)
	}
	if cache {
		d.metadata.ApplyRequestHeaders(req.Header)
	}
	if resume {
		req.Header.Set("Range", "bytes="+strconv.FormatInt(d.metadata.Offset, 10)+"-")
		if d.metadata.ETag != "" {
			req.Header.Set("If-Range", d.metadata.ETag)
		} else if d.metadata.LastModified > 0 {
			req.Header.Set("If-Range", time.Unix(d.metadata.LastModified, 0).UTC().Format(http.TimeFormat))
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, errors.Extend(err, "下载请求失败，地址=%s", d.url.String())
	}
	return resp, nil
}

func responseError(resp *http.Response) error {
	return errors.NewAnonymous("下载请求失败：状态=%s，地址=%s", resp.Status, resp.Request.URL.String())
}

func contentRange(resp *http.Response, offset int64) (int64, error) {
	var start, end, total int64
	value := resp.Header.Get("Content-Range")
	n, err := fmt.Sscanf(value, "bytes %d-%d/%d", &start, &end, &total)
	if err != nil || n != 3 || value != fmt.Sprintf("bytes %d-%d/%d", start, end, total) ||
		!strings.EqualFold(resp.Header.Get("Accept-Ranges"), "bytes") ||
		start != offset || end < start || total <= end ||
		(resp.ContentLength >= 0 && resp.ContentLength != end-start+1) || end != total-1 {
		return 0, errors.NewAnonymous("服务器返回的续传范围无效：%s", value)
	}
	return total, nil
}
