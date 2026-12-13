package downloadtools

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync"
	"testing"
	"time"
)

var testContent = []byte("用于下载和断点续传的测试数据，包含多个字节。")
var testModified = time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)

const testETag = `"download-v1"`

var testServer *httptest.Server
var slowRelease = make(chan struct{})
var testRequests = struct {
	sync.Mutex
	byID map[string][]*http.Request
}{byID: make(map[string][]*http.Request)}

func TestMain(m *testing.M) {
	testServer = httptest.NewServer(http.HandlerFunc(serveDownloadTest))
	code := m.Run()
	testServer.Close()
	os.Exit(code)
}

func serveDownloadTest(w http.ResponseWriter, r *http.Request) {
	testRequests.Lock()
	id := r.URL.Query().Get("id")
	testRequests.byID[id] = append(testRequests.byID[id], r.Clone(r.Context()))
	testRequests.Unlock()

	if r.URL.Path == "/redirect" {
		http.Redirect(w, r, "/file?"+r.URL.RawQuery, http.StatusFound)
		return
	}
	if r.URL.Path == "/missing" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("ETag", testETag)
	if r.URL.Path == "/slow" {
		w.Header().Set("Content-Length", strconv.Itoa(len(testContent)))
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write(testContent[:8]); err != nil {
			return
		}
		w.(http.Flusher).Flush()
		select {
		case <-slowRelease:
			// 客户端取消后连接可能关闭，此时无需再次写入。
			_, _ = w.Write(testContent[8:])
		case <-r.Context().Done():
		}
		return
	}
	if r.URL.Path == "/interrupted" {
		w.Header().Set("Content-Length", strconv.Itoa(len(testContent)))
		w.Header().Set("Last-Modified", testModified.Format(http.TimeFormat))
		w.WriteHeader(http.StatusOK)
		// 故意提前结束响应，模拟下载中断。
		_, _ = w.Write(testContent[:8])
		return
	}
	if r.URL.Path == "/no-validation" && r.Method == http.MethodGet && r.Header.Get("Range") != "" {
		var start int
		if _, err := fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-", &start); err != nil || start < 0 || start >= len(testContent) {
			http.Error(w, "无效范围", http.StatusBadRequest)
			return
		}
		w.Header().Del("ETag")
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, len(testContent)-1, len(testContent)))
		w.Header().Set("Content-Length", strconv.Itoa(len(testContent)-start))
		w.WriteHeader(http.StatusPartialContent)
		// 客户端取消后连接可能关闭，此时无需再次写入。
		_, _ = w.Write(testContent[start:])
		return
	}
	if (r.URL.Path == "/bad-range" || r.URL.Path == "/bad-get-range" && r.Method == http.MethodGet) && r.Header.Get("Range") != "" {
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Range", "bytes 0-5/100")
		w.WriteHeader(http.StatusPartialContent)
		return
	}
	if r.URL.Path == "/restart" && r.Method == http.MethodGet {
		r = r.Clone(r.Context())
		r.Header.Del("Range")
		r.Header.Del("If-Range")
	}
	http.ServeContent(w, r, "test", testModified, bytes.NewReader(testContent))
}

func requestsFor(id string) []*http.Request {
	testRequests.Lock()
	defer testRequests.Unlock()
	requests := testRequests.byID[id]
	delete(testRequests.byID, id)
	return requests
}
