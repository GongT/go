package logger

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/gongt/go/x/system/fpath"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type publicSpecial struct{}

func (publicSpecial) Console() string  { return "原样内容" }
func (publicSpecial) JsonFile() string { return `{"event":"clear"}` }

func TestPublicLoggerAPI(t *testing.T) {
	defer mytest.StartTesting(t)()
	t.Setenv("LOGGER_RUN_DIR", "")
	store := fpath.New(t.TempDir()).Join("main.jsonl").Raw()
	require.NoError(t, Init(Store(store), Tag("public"), Console(LevelTrace), File(LevelTrace)))
	t.Cleanup(func() {
		require.NoError(t, Close())
	})
	require.NoError(t, Default().Capture())

	// 公开包函数、子日志和标准 slog 共用同一运行时和捕获范围。
	_, _, packageLine, ok := runtime.Caller(0)
	require.True(t, ok)
	Info("包级消息")
	WarnContext(context.Background(), "上下文消息")
	_, _, formattedLine, ok := runtime.Caller(0)
	require.True(t, ok)
	Infof("格式化%d", 42)
	_, _, attrsLine, ok := runtime.Caller(0)
	require.True(t, ok)
	require.NoError(t, LogAttrs(context.Background(), LevelInfo, "属性消息", slog.Int("id", 1)))
	_, _, childLine, ok := runtime.Caller(0)
	require.True(t, ok)
	Extend("child").WithGroup("request").With("id", 2).Info("子日志消息")
	_, _, specialLine, ok := runtime.Caller(0)
	require.True(t, ok)
	require.NoError(t, Special(publicSpecial{}))
	slog.Log(context.Background(), LevelSpecial, "标准特殊消息")
	compressed, err := Create(Store("worker.jsonl.gz"), Tag("worker"))
	require.NoError(t, err)
	compressed.Info("压缩子日志")
	buffer := string(Default().Buffer())
	assert.Contains(t, buffer, "[public][INFO] 包级消息")
	assert.Contains(t, buffer, "[public:child][INFO] 子日志消息 request.id=2")
	assert.Contains(t, buffer, "原样内容标准特殊消息")
	require.NoError(t, Default().Discard())

	// 公开 Create 创建的 gzip 子日志在运行时即可读取。
	childPath := fpath.New(os.Getenv("LOGGER_RUN_DIR")).Join("worker.jsonl.gz").Raw()
	childData, err := os.ReadFile(childPath)
	require.NoError(t, err)
	reader, err := gzip.NewReader(bytes.NewReader(childData))
	require.NoError(t, err)
	plain, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.NoError(t, reader.Close())
	var childRecord map[string]any
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(plain), &childRecord))
	assert.Equal(t, "压缩子日志", childRecord["msg"])
	assert.Equal(t, "worker", childRecord["tag"])

	// 包级转发保留真实调用源，普通文件时间为 Unix 秒。
	data, err := os.ReadFile(fpath.New(os.Getenv("LOGGER_RUN_DIR")).Join("main.jsonl").Raw())
	require.NoError(t, err)
	found := make(map[string]bool)
	expectedLines := map[string]int{
		"包级消息":  packageLine + 2,
		"格式化42": formattedLine + 2,
		"属性消息":  attrsLine + 2,
		"子日志消息": childLine + 2,
		"特殊接口":  specialLine + 2,
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var record map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &record))
		message, _ := record["msg"].(string)
		if message == "" && record["level"] == "SPECIAL" {
			if record["message"] == "标准特殊消息" {
				message = "标准特殊消息"
			} else {
				message = "特殊接口"
			}
		}
		switch message {
		case "包级消息", "上下文消息", "格式化42", "属性消息", "子日志消息", "特殊接口", "标准特殊消息":
			expectedTag := "public"
			if message == "子日志消息" {
				expectedTag = "public:child"
			}
			assert.Equal(t, expectedTag, record["tag"], "消息=%s", message)
			source, ok := record["source"].(map[string]any)
			require.True(t, ok)
			assert.Contains(t, source["function"], "TestPublicLoggerAPI")
			if expectedLine, ok := expectedLines[message]; ok {
				assert.Contains(t, source["file"], "logger_test.go")
				assert.Equal(t, float64(expectedLine), source["line"], "消息=%s", message)
			}
			if record["level"] != "SPECIAL" {
				_, ok := record["time"].(float64)
				assert.True(t, ok)
			}
			found[message] = true
		}
	}
	assert.Len(t, found, 7)
}

func TestLazyInitializationFailure(t *testing.T) {
	defer mytest.StartTesting(t)()
	if os.Getenv("LOGGER_PUBLIC_FAILURE_TEST") != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestLazyInitializationFailure$")
		cmd.Env = append(os.Environ(), "LOGGER_PUBLIC_FAILURE_TEST=1")
		output, err := cmd.CombinedOutput()
		require.NoError(t, err, "独立进程测试失败：%s", output)
		return
	}

	// 惰性初始化失败时，有错误返回值的入口直接返回原始错误。
	t.Setenv("LOGGER_RUN_DIR", "")
	t.Setenv("DEBUG", "[")
	_, err := Create(Store("child.jsonl"))
	require.ErrorContains(t, err, "DEBUG标签通配符无效")
	assert.ErrorContains(t, Set(File(LevelInfo)), "DEBUG标签通配符无效")
	assert.ErrorContains(t, Close(), "DEBUG标签通配符无效")
	assert.ErrorContains(t, LogE(context.Background(), LevelInfo, "消息"), "DEBUG标签通配符无效")
	assert.ErrorContains(t, LogAttrs(context.Background(), LevelInfo, "消息"), "DEBUG标签通配符无效")
	assert.ErrorContains(t, Special(publicSpecial{}), "DEBUG标签通配符无效")

	// 无错误返回值的入口不会静默忽略初始化失败。
	assert.Panics(t, func() { Default() })
	assert.Panics(t, func() { Info("消息") })
}
