package downloadtools

import "io"

// Notify 表示下载过程中的通知信息，包括总字节数、已下载字节数、是否完成以及是否发生错误。
//
// 此结构在其channel中只有一个实例，状态更新时会覆盖之前的值
type Notify struct {
	totalBytes      int64 // 总字节数(如果服务器没有提供 Content-Length，则为 -1)
	DownloadedBytes int64 // 已下载的字节数，总是小于等于 TotalBytes

	Completed bool  // 是否下载完成，只有在最终一个消息中存在，此前为 false，且与 DownloadedBytes 是否等于 TotalBytes 无关
	Error     error // 是否下载错误，只在最终一个消息中存在，此前为 nil
}

// IsDone 返回下载是否完成，包括下载成功或发生错误的情况。
func (n *Notify) IsDone() bool {
	return n.Completed || n.Error != nil
}

// Progress 返回从0-1的百分比。如果总字节数未知，则返回 0。
func (n *Notify) Progress() float64 {
	return float64(n.DownloadedBytes) / float64(n.totalBytes)
}

// Percent 返回从0-100的百分比。如果总字节数未知，则返回 0。
func (n *Notify) Percent() int64 {
	return n.DownloadedBytes * 100 / n.totalBytes
}

// IsDeterminate 返回下载是否为确定的，即总字节数已知且已下载字节数有效，此时可以计算百分比。
//
// 无效时计算百分比的行为未定义。
func (n *Notify) IsDeterminate() bool {
	return n.totalBytes > 0 && n.DownloadedBytes >= 0
}

type progressWriter struct {
	writer     io.Writer
	downloader *downloader
}

func (w *progressWriter) Write(p []byte) (int, error) {
	n, err := w.writer.Write(p)
	w.downloader.metadata.Offset += int64(n)
	w.downloader.sendNotify(false, nil)
	return n, err
}

func (d *downloader) sendNotify(completed bool, err error) {
	n := Notify{Completed: completed, Error: err, totalBytes: -1, DownloadedBytes: -1}
	if d.metadata != nil {
		n.totalBytes = d.metadata.TotalBytes
		n.DownloadedBytes = d.metadata.Offset
	}
	select {
	case <-d.notify:
	default:
	}
	d.notify <- n
}
