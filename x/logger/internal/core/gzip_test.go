package core

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/gongt/go/x/system/fpath"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readCompressedRecords(t *testing.T, path string) []map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(data), 2)
	assert.Equal(t, []byte{0x1f, 0x8b}, data[:2])
	reader, err := gzip.NewReader(bytes.NewReader(data))
	require.NoError(t, err)
	plain, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.NoError(t, reader.Close())
	var records []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(string(plain)), "\n") {
		var record map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &record))
		records = append(records, record)
	}
	return records
}

func TestGzipMainAndChildFiles(t *testing.T) {
	defer mytest.StartTesting(t)()
	t.Setenv("LOGGER_RUN_DIR", "")
	require.NoError(t, ApplyTags("*"))
	cfg := defaultConfig()
	cfg.store = fpath.New(t.TempDir()).Join("main.jsonl.gz").Raw()
	cfg.tag = "main"
	cfg.consoleLevel = LevelTrace
	cfg.fileLevel = LevelTrace
	rt, err := newRuntime(cfg)
	require.NoError(t, err)
	var output bytes.Buffer
	rt.console = newConsoleController(&output)
	parent := newLogger(rt, nil, "main", nil)
	childFile, err := rt.openChild("worker.jsonl.gz")
	require.NoError(t, err)
	child := newLoggerConfigured(rt, nil, parent.node, "worker", childFile, &rt.consoleEnabled, nil)

	// 普通和特殊记录写入 gzip，未关闭时即可完整解压。
	parent.Info("主日志")
	require.NoError(t, parent.Special(testSpecial{file: `{"event":"clear"}`}))
	child.Debug("子日志")
	mainRecords := readCompressedRecords(t, rt.mainFile.path)
	require.Len(t, mainRecords, 2)
	assert.Equal(t, "主日志", mainRecords[0]["msg"])
	assert.Equal(t, "main", mainRecords[0]["tag"])
	assert.Equal(t, "main", mainRecords[1]["tag"])
	assert.Equal(t, map[string]any{"event": "clear"}, mainRecords[1]["message"])
	childRecords := readCompressedRecords(t, childFile.path)
	require.Len(t, childRecords, 1)
	assert.Equal(t, "子日志", childRecords[0]["msg"])
	assert.Equal(t, "worker", childRecords[0]["tag"])

	// 关闭时的捕获提示同样写入压缩文件，且关闭后仍可完整解压。
	require.NoError(t, parent.Capture())
	parent.Info("关闭前捕获")
	require.NoError(t, rt.close())
	assert.Contains(t, output.String(), "关闭前捕获")
	mainRecords = readCompressedRecords(t, rt.mainFile.path)
	require.Len(t, mainRecords, 4)
	assert.Equal(t, "关闭前捕获", mainRecords[2]["msg"])
	assert.Equal(t, "关闭时刷新未完成的控制台捕获", mainRecords[3]["msg"])
	assert.Equal(t, "main", mainRecords[3]["tag"])
	assert.Len(t, readCompressedRecords(t, childFile.path), 1)
}

func TestGzipConcurrentAppends(t *testing.T) {
	defer mytest.StartTesting(t)()
	t.Setenv("LOGGER_RUN_DIR", "")
	cfg := defaultConfig()
	cfg.store = fpath.New(t.TempDir()).Join("shared.jsonl.gz").Raw()
	cfg.consoleEnable = false
	rt, err := newRuntime(cfg)
	require.NoError(t, err)
	first := newLogger(rt, nil, "first", nil)
	secondFile, err := rt.openChild("shared.jsonl.gz")
	require.NoError(t, err)
	second := newLoggerConfigured(rt, nil, first.node, "second", secondFile, &rt.consoleEnabled, nil)

	// 两个独立文件句柄并发追加时，每条记录均可完整解压。
	results := make(chan error, 2)
	var workers sync.WaitGroup
	for index, logger := range []*Logger{first, second} {
		workers.Go(func() {
			for sequence := range 30 {
				if err := logger.LogE(context.Background(), LevelInfo, fmt.Sprintf("%d-%d", index, sequence)); err != nil {
					results <- err
					return
				}
			}
		})
	}
	workers.Wait()
	close(results)
	for err := range results {
		assert.NoError(t, err)
	}
	require.NoError(t, rt.close())
	records := readCompressedRecords(t, rt.mainFile.path)
	require.Len(t, records, 60)
	messages := make(map[string]bool)
	for _, record := range records {
		message, ok := record["msg"].(string)
		require.True(t, ok)
		assert.False(t, messages[message])
		messages[message] = true
	}
	assert.Len(t, messages, 60)
}

func TestGzipWriteFailure(t *testing.T) {
	defer mytest.StartTesting(t)()
	t.Setenv("LOGGER_RUN_DIR", "")
	cfg := defaultConfig()
	cfg.store = fpath.New(t.TempDir()).Join("main.jsonl.gz").Raw()
	cfg.consoleEnable = false
	rt, err := newRuntime(cfg)
	require.NoError(t, err)
	logger := newLogger(rt, nil, "main", nil)

	// 压缩后的底层文件写入错误必须返回给调用方。
	require.NoError(t, rt.mainFile.file.Close())
	assert.ErrorIs(t, logger.LogE(context.Background(), LevelInfo, "写入失败"), os.ErrClosed)
	assert.ErrorIs(t, rt.close(), os.ErrClosed)
}
