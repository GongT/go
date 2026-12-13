# 简易文件下载器

主要功能

- 支持从指定 URL 下载文件，输出 io.Writer
- 支持断点续传、etag、last-modified
	- 通过DownloadMetadata结构体传入/传出下载状态以实现断点续传、缓存
- 一个 io.Writer -> 文件输出
	- 可以自动管理结构体（存为json文件），也可手动管理
	- 下载到临时文件并改名
- 异步操作，支持进度的实时通道通知
- Wait 方法用于等待下载完成并可以获取错误对象

## 使用

```go
download := downloadtools.Download(sourceURL, downloadtools.File(targetPath))
download.Start()
for progress := range download.Notifications() {
	// 处理进度和完成通知
}
if err := download.Wait(); err != nil {
	return err
}
```

`Start` 异步启动下载；`Notifications` 的单元素缓冲区只保留最新状态，完成通知在通道关闭前保留。也可以不读取通知，直接调用 `Wait`。下载结束后可通过 `Clear(false)` 清理元数据和部分文件并保留结果，或通过 `Clear(true)` 同时删除结果。

`Stream` 接受写入器工厂以及可选的元数据指针；传入指针时会原地更新。重置时工厂收到 `true`，需要清空已有内容；调用方负责持久化流目标的元数据。


## 断点续传和缓存机制

- 缓存头: 请求时指 `If-None-Match`；响应时指 `ETag`
- 续传头: 请求时指 `Range` / `If-Range` / `If-Match`；响应时指 `Content-Range`
- 存在 `Last-Modified` 时，已完成文件的缓存预检发送 `If-Modified-Since`；续传使用 `If-Range`，避免条件缓存头导致服务器返回 304 而无法验证范围
- 始终需要注意: 所有这些机制都不是绝对可靠的，要考虑到服务器可能不支持。但我们不考虑服务器实现错误、不规范的情况。
- 大部分文件支持自定义逻辑，但不做响应测试和验证，仅以文件模式为准
	- `结果文件` 指最终下载完成的文件，例如 `/mnt/download/example.txt`
	- `部分下载` 指尚未完成的下载文件，例如 `/mnt/download/.example.txt.downloading`
	- `元数据` 指与下载文件对应的 JSON 文件，例如 `/mnt/download/example.txt.meta.json`
		- 存在元数据: 要求不仅文件存在，ETag 和 Last-Modified 至少有一个有效
	- `部分下载`、`元数据` 均以结果文件计算得到，不支持修改
- 规范要求弱ETag不参与续传验证，但本项目不遵守此规则，无条件发送，由服务器自行决定 If-x 的使用方式（返回206还是200）。实现中即不对ETag字符串做任何除非空以外的判断。
- 不进行出错重试，所有错误都直接返回给调用方，但meta信息和部分下载文件会保留。

## HTTP 说明

| 头 | 方向 | 说明 |
| --- | --- | --- |
| ETag | 响应 | 服务器返回的 ETag |
| Last-Modified | 响应 | 服务器返回的 Last-Modified |
| Accept-Ranges: bytes | 响应 | 确认服务器支持范围请求 |
| ** | ** | ** |
| If-Modified-Since | 请求 | 缓存预检时发送 |
| If-None-Match | 请求 | 检查`结果文件`的 ETag |
| If-Range | 请求 | 如果有`部分下载`，检查是否可以继续下载 |
| *If-Match* | 请求 | 同上，但本项目不使用 |
| Range | 请求 | 指定下载的字节范围，本项目中只有起始位置 |

## 流程

#### 下载前预检

1. 开始
1. 如果`结果文件`存在，且有`元数据`
	1. 发送HEAD请求，带有`缓存头`
	1. 根据响应头判断是否需要重新下载
		- 304 Not Modified: 结束（短路流程）
		- 200 OK: 结束（重新开始）
1. 如果`部分下载`存在，且有`元数据`
	1. 发送HEAD请求，带有 `Range/If-Range`
	1. 根据响应头判断是否可以继续下载
		- 206 Partial Content: 结束（继续下载）
		- 200 OK: 结束（重新开始）
1. 都不满足: 结束（重新开始）

下载响应的 ETag 和 Last-Modified 会保存为元数据；续传响应未提供这些头时保留原值。

- 短路流程: 跳过整个下载过程，直接发送complete事件并结束
- 重新开始: 删除本地所有数据，然后进入下载流程
	*需确保元数据与下载文件保持一致，例如服务器返回200需要重新下载时，应同时删除所有文件，不能因为其中一个失败而跳过删除另一个。*
- 继续下载: 直接进入下载流程

#### 下载流程

- 如果是从头开始下载
	- 创建临时文件
	- 发送 GET 请求
	- 将响应写入临时文件
- 如果是断点续传
	- 打开部分下载文件
	- 发送带有 Range 的 GET 请求
	- 检查响应状态码是否仍然是 206，且`Accept-Ranges: bytes`、`Content-Range`仍然正确
	- 将响应追加到部分下载文件
	- 如果 GET 返回 200，则清除旧数据并使用该响应重新下载
- 下载完成后重命名为结果文件
