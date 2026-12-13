package downloadtools

import (
	"net/http"
	"strconv"
	"time"
)

type DownloadMetadata struct {
	ETag         string `json:"etag"`
	LastModified int64  `json:"last_modified"` // unix timestamp 秒
	Offset       int64  // 当前已下载的字节数

	SupportRange bool  // 服务器是否支持断点续传
	TotalBytes   int64 // 总字节数(如果服务器没有提供 Content-Length，则为 -1)
}

func (m *DownloadMetadata) ParseResponse(header http.Header) {
	m.ETag = header.Get("ETag")
	m.LastModified = 0
	if lm := header.Get("Last-Modified"); lm != "" {
		if t, err := http.ParseTime(lm); err == nil {
			m.LastModified = t.Unix()
		}
	}

	m.SupportRange = header.Get("Accept-Ranges") == "bytes"
	if totalBytes, err := strconv.ParseInt(header.Get("Content-Length"), 10, 64); err != nil {
		m.TotalBytes = -1
	} else {
		m.TotalBytes = totalBytes
	}
}

func (m *DownloadMetadata) ApplyRequestHeaders(header http.Header) {
	if m.ETag != "" {
		header.Set("If-None-Match", m.ETag)
	}
	if m.LastModified > 0 {
		header.Set("If-Modified-Since", time.Unix(m.LastModified, 0).UTC().Format(http.TimeFormat))
	}
}
