package downloadtools

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/gongt/go/internal/myenv/mytest"
	fpath "github.com/gongt/go/x/system/path"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testDownload(t *testing.T, path, endpoint string) (*downloader, []Notify) {
	t.Helper()
	d := Download(testServer.URL+endpoint+"?id="+t.Name(), File(path))
	d.Start()
	var notifications []Notify
	for n := range d.Notifications() {
		notifications = append(notifications, n)
	}
	require.NoError(t, d.Wait(), "下载应当成功")
	return d, notifications
}

func TestFileDownloadAndCache(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 首次下载保存文件和元数据，并保证最终通知可被读取。
	path := fpath.INew(t.TempDir()).Join("download.bin")
	d, notifications := testDownload(t, path.Raw(), "/file")
	data, err := os.ReadFile(path.Raw())
	require.NoError(t, err)
	assert.Equal(t, testContent, data)
	require.NotEmpty(t, notifications)
	last := notifications[len(notifications)-1]
	assert.True(t, last.Completed)
	assert.NoError(t, last.Error)
	assert.Equal(t, int64(len(testContent)), last.DownloadedBytes)
	assert.Equal(t, int64(100), last.Percent())
	assert.NoError(t, d.Wait())
	_, err = os.Stat(path.Dir().Join(".download.bin.downloading").Raw())
	assert.True(t, os.IsNotExist(err))
	_, err = os.Stat(path.Dir().Join("download.bin.meta.json").Raw())
	require.NoError(t, err)

	// 再次下载时使用条件 HEAD，304 后不发送 GET。
	_, _ = testDownload(t, path.Raw(), "/file")
	requests := requestsFor(t.Name())
	require.Len(t, requests, 2)
	assert.Equal(t, http.MethodGet, requests[0].Method)
	assert.Equal(t, http.MethodHead, requests[1].Method)
	assert.Equal(t, testETag, requests[1].Header.Get("If-None-Match"))
	assert.NotEmpty(t, requests[1].Header.Get("If-Modified-Since"))
}

func TestResumeAndRestart(t *testing.T) {
	defer mytest.StartTesting(t)()

	for _, endpoint := range []string{"/file", "/restart", "/no-validation"} {
		t.Run(endpoint, func(t *testing.T) {
			// 从已有的部分文件和元数据恢复，或在 GET 退化为 200 时重新开始。
			path := fpath.INew(t.TempDir()).Join("download.bin")
			temp := File(path).temp
			const offset = 8
			require.NoError(t, os.WriteFile(temp.Raw(), testContent[:offset], 0644))
			meta := newFileMeta(path)
			meta.Metadata = DownloadMetadata{ETag: testETag, LastModified: testModified.Unix()}
			require.NoError(t, meta.Save())
			_, notifications := testDownload(t, path.Raw(), endpoint)
			data, err := os.ReadFile(path.Raw())
			require.NoError(t, err)
			assert.Equal(t, testContent, data)
			require.NoError(t, meta.Read())
			assert.Equal(t, testETag, meta.Metadata.ETag)
			assert.Equal(t, testModified.Unix(), meta.Metadata.LastModified)
			assert.Equal(t, int64(len(testContent)), notifications[len(notifications)-1].DownloadedBytes)
			requests := requestsFor(t.Name())
			require.Len(t, requests, 2)
			for _, req := range requests {
				assert.Equal(t, "bytes="+strconv.Itoa(offset)+"-", req.Header.Get("Range"))
				assert.Equal(t, testETag, req.Header.Get("If-Range"))
			}
		})
	}
}

func TestRedirect(t *testing.T) {
	defer mytest.StartTesting(t)()

	// GET 和条件 HEAD 均遵循重定向，并保留必要的请求头。
	path := fpath.INew(t.TempDir()).Join("redirect.bin")
	_, _ = testDownload(t, path.Raw(), "/redirect")
	_, _ = testDownload(t, path.Raw(), "/redirect")
	data, err := os.ReadFile(path.Raw())
	require.NoError(t, err)
	assert.Equal(t, testContent, data)
	requests := requestsFor(t.Name())
	require.Len(t, requests, 4)
	assert.Equal(t, "/file", requests[3].URL.Path)
	assert.Equal(t, http.MethodHead, requests[3].Method)
	assert.Equal(t, testETag, requests[3].Header.Get("If-None-Match"))
}

func TestDownloadFailurePreservesPartial(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 意外中断时返回错误并保留部分文件及服务器元数据。
	path := fpath.INew(t.TempDir()).Join("partial.bin")
	d := Download(testServer.URL+"/interrupted?id="+t.Name(), File(path))
	d.Start()
	require.Error(t, d.Wait())
	n, ok := <-d.Notifications()
	require.True(t, ok)
	assert.True(t, n.Completed)
	assert.Error(t, n.Error)
	data, err := os.ReadFile(File(path).temp.Raw())
	require.NoError(t, err)
	assert.Equal(t, testContent[:8], data)
	meta := newFileMeta(path)
	require.NoError(t, meta.Read())
	assert.Equal(t, testETag, meta.Metadata.ETag)
	assert.Equal(t, testModified.Unix(), meta.Metadata.LastModified)

	// 后续下载可根据保留的数据续传。
	_, _ = testDownload(t, path.Raw(), "/file")
	data, err = os.ReadFile(path.Raw())
	require.NoError(t, err)
	assert.Equal(t, testContent, data)
}

func TestInvalidRangeAndHTTPError(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 续传响应范围无效时拒绝写入，也不删除已有部分文件。
	for _, endpoint := range []string{"/bad-range", "/bad-get-range"} {
		path := fpath.INew(t.TempDir()).Join("bad.bin")
		temp := File(path).temp
		require.NoError(t, os.WriteFile(temp.Raw(), testContent[:8], 0644))
		meta := newFileMeta(path)
		meta.Metadata.ETag = testETag
		require.NoError(t, meta.Save())
		d := Download(testServer.URL+endpoint+"?id="+t.Name(), File(path))
		d.Start()
		require.ErrorContains(t, d.Wait(), "续传范围无效")
		data, err := os.ReadFile(temp.Raw())
		require.NoError(t, err)
		assert.Equal(t, testContent[:8], data)
	}

	// 非成功状态与无效 URL 均通过 Wait 和完成通知返回。
	for _, source := range []string{testServer.URL + "/missing?id=" + t.Name(), "not-a-url"} {
		d := Download(source, File(fpath.INew(t.TempDir()).Join("out")))
		d.Start()
		require.Error(t, d.Wait())
		n := <-d.Notifications()
		assert.True(t, n.Completed)
		assert.Error(t, n.Error)
	}
}

func TestProgressAndClear(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 服务端暂停响应时仍能收到进度，下载未结束时禁止清理。
	path := fpath.INew(t.TempDir()).Join("slow.bin")
	release := make(chan struct{})
	slowRelease = release
	var once sync.Once
	defer once.Do(func() { close(release) })
	d := Download(testServer.URL+"/slow?id="+t.Name(), File(path))
	d.Start()
	select {
	case n := <-d.Notifications():
		assert.False(t, n.Completed)
		assert.Equal(t, int64(8), n.DownloadedBytes)
	case <-time.After(5 * time.Second):
		require.FailNow(t, "等待下载进度超时")
	}
	require.Error(t, d.Clear(true))
	once.Do(func() { close(release) })
	require.NoError(t, d.Wait())

	// 清理缓存可保留结果文件，再次清理时可以删除结果。
	require.NoError(t, d.Clear(false))
	_, err := os.Stat(path.Raw())
	require.NoError(t, err)
	_, err = os.Stat(path.Dir().Join("slow.bin.meta.json").Raw())
	assert.True(t, os.IsNotExist(err))
	require.NoError(t, d.Clear(true))
	_, err = os.Stat(path.Raw())
	assert.True(t, os.IsNotExist(err))
}

func TestStaleFile(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 缓存验证失败后，旧结果和旧的部分文件均被替换。
	path := fpath.INew(t.TempDir()).Join("old.bin")
	require.NoError(t, os.WriteFile(path.Raw(), []byte("旧文件"), 0644))
	temp := File(path).temp
	require.NoError(t, os.WriteFile(temp.Raw(), []byte("旧部分文件"), 0644))
	meta := newFileMeta(path)
	meta.Metadata.ETag = `"old"`
	require.NoError(t, meta.Save())
	_, _ = testDownload(t, path.Raw(), "/file")
	data, err := os.ReadFile(path.Raw())
	require.NoError(t, err)
	assert.Equal(t, testContent, data)
	_, err = os.Stat(temp.Raw())
	assert.True(t, os.IsNotExist(err))
	requests := requestsFor(t.Name())
	require.Len(t, requests, 2)
	assert.Equal(t, http.MethodHead, requests[0].Method)
	assert.Equal(t, http.MethodGet, requests[1].Method)
	assert.Empty(t, requests[1].Header.Get("If-None-Match"))
}

type testStream struct{ *bytes.Buffer }

func (s testStream) Close() error { return nil }

func TestStreamAndCancellation(t *testing.T) {
	defer mytest.StartTesting(t)()

	// 流目标在重置时重新创建，并将实际元数据返回给调用方。
	var output bytes.Buffer
	meta := &DownloadMetadata{}
	target := Stream(func(reset bool) (io.WriteCloser, error) {
		if reset {
			output.Reset()
		}
		return testStream{&output}, nil
	}, meta)
	d := Download(testServer.URL+"/file?id="+t.Name(), target)
	d.Start()
	require.NoError(t, d.Wait())
	assert.Equal(t, testContent, output.Bytes())
	assert.Equal(t, testETag, meta.ETag)
	assert.Equal(t, int64(len(testContent)), meta.Offset)

	// 调用方提供的部分流和元数据可以继续下载。
	output.Reset()
	_, err := output.Write(testContent[:8])
	require.NoError(t, err)
	*meta = DownloadMetadata{ETag: testETag, Offset: 8}
	d = Download(testServer.URL+"/file?id="+t.Name(), target)
	d.Start()
	require.NoError(t, d.Wait())
	assert.Equal(t, testContent, output.Bytes())
	assert.Equal(t, int64(len(testContent)), meta.Offset)

	// 已取消的上下文不会被当作成功。
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	d = DownloadContext(ctx, testServer.URL+"/file?id="+t.Name(), File(fpath.INew(t.TempDir()).Join("out")))
	d.Start()
	require.ErrorIs(t, d.Wait(), context.Canceled)

	// 无效的目标和流工厂通过 Wait 返回错误，而不是令后台协程崩溃。
	d = Download(testServer.URL, nil)
	d.Start()
	require.ErrorContains(t, d.Wait(), "下载目标不能为空")
	d = Download(testServer.URL, Stream(nil, nil))
	d.Start()
	require.ErrorContains(t, d.Wait(), "下载流工厂不能为空")
}
