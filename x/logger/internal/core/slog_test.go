package core

import (
	"bytes"
	"context"
	"encoding/json"
	stderrors "errors"
	"log"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/gongt/go/x/lifecycle/app/quit"
	"github.com/gongt/go/x/system/fpath"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func runSlogTestProcess(t *testing.T) bool {
	t.Helper()
	if os.Getenv("LOGGER_SLOG_TEST") == t.Name() {
		return true
	}
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
	cmd.Env = append(os.Environ(), "LOGGER_SLOG_TEST="+t.Name())
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "独立进程测试失败：%s", output)
	return false
}

type failingConsoleWriter struct {
	err error
}

func (w failingConsoleWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func TestSlogDefaultIntegration(t *testing.T) {
	defer mytest.StartTesting(t)()
	if !runSlogTestProcess(t) {
		return
	}
	t.Setenv("LOGGER_RUN_DIR", "")
	require.NoError(t, ApplyTags(""))
	var output bytes.Buffer
	controller = newConsoleController(&output)
	previous := slog.Default()

	// 初始化失败不改变全局 slog，显式初始化成功后才安装默认处理器。
	require.Error(t, Init(nil))
	assert.Same(t, previous, slog.Default())
	blockedRoot := t.TempDir()
	require.NoError(t, os.WriteFile(fpath.New(blockedRoot).Join("latest").Raw(), []byte("保留"), 0o644))
	require.Error(t, Init(Store(fpath.New(blockedRoot).Join("main.jsonl").Raw())))
	assert.Same(t, previous, slog.Default())
	store := fpath.New(t.TempDir()).Join("main.jsonl").Raw()
	require.NoError(t, Init(Store(store), Tag("main"), Console(LevelWarn), File(LevelDebug)))
	installed := slog.Default()
	assert.NotSame(t, previous, installed)

	// 标准 slog、属性分组和标准 log 共用配置，控制台与文件分别过滤。
	slog.Debug("仅文件调试", "attempt", 2)
	slog.Info("仅文件信息")
	slog.Warn("两个输出", "key", "value")
	slog.Warn("保留用户属性", "logger_internal_message", "用户值")
	derived := slog.With("request", 42).WithGroup("http")
	slog.With("request", 42).WithGroup("http").Info("分组属性", "status", 200)
	slog.LogAttrs(context.Background(), slog.LevelInfo, "属性列表", slog.String("kind", "slog"))
	log.Print("标准日志桥接")
	assert.Contains(t, output.String(), "[main][WARN] 两个输出 key=value")
	assert.Contains(t, output.String(), "[main][WARN] 保留用户属性 logger_internal_message=用户值")
	assert.NotContains(t, output.String(), "仅文件调试")
	assert.NotContains(t, output.String(), "仅文件信息")
	data, err := os.ReadFile(Default().file.path)
	require.NoError(t, err)
	var records []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var record map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &record))
		records = append(records, record)
	}
	byMessage := make(map[string]map[string]any)
	for _, record := range records {
		byMessage[record["msg"].(string)] = record
	}
	assert.Contains(t, byMessage, "仅文件调试")
	assert.Contains(t, byMessage, "仅文件信息")
	assert.Contains(t, byMessage, "标准日志桥接")
	assert.Equal(t, "main", byMessage["仅文件调试"]["tag"])
	assert.Equal(t, "main", byMessage["分组属性"]["tag"])
	assert.Equal(t, "用户值", byMessage["保留用户属性"]["logger_internal_message"])
	assert.Equal(t, float64(42), byMessage["分组属性"]["request"])
	assert.Equal(t, map[string]any{"status": float64(200)}, byMessage["分组属性"]["http"])
	assert.Equal(t, "slog", byMessage["属性列表"]["kind"])
	source, ok := byMessage["两个输出"]["source"].(map[string]any)
	require.True(t, ok)
	assert.Contains(t, source["file"], "slog_test.go")
	assert.Contains(t, source["function"], "TestSlogDefaultIntegration")

	// 标准 slog 也可通过特殊级别写入原始控制台内容及对应文件记录。
	slog.Log(context.Background(), LevelSpecial, "标准特殊消息")
	assert.Contains(t, output.String(), "标准特殊消息")
	data, err = os.ReadFile(Default().file.path)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"message":"标准特殊消息"`)

	// 标准 slog 输出遵循捕获和标签覆盖，禁用标签不影响文件。
	require.NoError(t, Default().Capture())
	slog.Warn("捕获标准日志")
	assert.Contains(t, string(Default().Buffer()), "捕获标准日志")
	assert.NotContains(t, output.String(), "捕获标准日志")
	require.NoError(t, Default().Done())
	assert.Contains(t, output.String(), "捕获标准日志")
	Default().DisableTag()
	slog.Error("标签禁用")
	assert.NotContains(t, output.String(), "标签禁用")
	data, err = os.ReadFile(Default().file.path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "标签禁用")
	Default().EnableTag()

	// 动态修改级别即时影响标准 slog，两个输出仍分别过滤。
	require.NoError(t, Default().Set(Console(LevelDebug), File(LevelError)))
	slog.Info("仅控制台信息")
	derived.Info("派生日志动态级别", "status", 201)
	assert.Contains(t, output.String(), "仅控制台信息")
	assert.Contains(t, output.String(), "派生日志动态级别 request=42 http.status=201")
	data, err = os.ReadFile(Default().file.path)
	require.NoError(t, err)
	assert.NotContains(t, string(data), "仅控制台信息")
	assert.NotContains(t, string(data), "派生日志动态级别")

	// 标准 slog 忽略写入错误，自有 LogE 仍直接返回同一错误。
	writeErr := stderrors.New("控制台写入失败")
	controller.writer = failingConsoleWriter{err: writeErr}
	slog.Warn("标准调用不返回错误")
	assert.NotPanics(t, func() { Default().Warn("便捷调用不返回错误") })
	assert.ErrorIs(t, Default().LogE(context.Background(), LevelWarn, "显式错误"), writeErr)
	controller.writer = &output
	assert.NoError(t, Default().LogE(context.Background(), LevelWarn, "恢复后的调用"))
	require.NoError(t, Default().Close())
	assert.Same(t, installed, slog.Default())
	slog.Error("关闭后不恢复默认值")
}

func TestSlogLazyInitialization(t *testing.T) {
	defer mytest.StartTesting(t)()
	if !runSlogTestProcess(t) {
		return
	}
	t.Setenv("LOGGER_RUN_DIR", "")
	t.Setenv("LOGS_DIRECTORY", t.TempDir())
	previous := slog.Default()

	// 懒初始化不修改 slog 默认值，也不能随后通过 Init 重复初始化。
	logger := Default()
	assert.Same(t, previous, slog.Default())
	assert.ErrorIs(t, Init(), ErrAlreadyInit)
	assert.Same(t, previous, slog.Default())
	require.NoError(t, logger.Close())
}

func TestConcurrentLazyInitialization(t *testing.T) {
	defer mytest.StartTesting(t)()
	if !runSlogTestProcess(t) {
		return
	}
	t.Setenv("LOGGER_RUN_DIR", t.TempDir())

	// 并发懒初始化只发布一个完整的默认实例。
	results := make(chan *Logger, 20)
	var workers sync.WaitGroup
	for range cap(results) {
		workers.Go(func() {
			results <- Default()
		})
	}
	workers.Wait()
	close(results)
	logger := Default()
	for result := range results {
		assert.Same(t, logger, result)
	}
	require.NoError(t, logger.Close())
}

func TestSlogQuitRegistration(t *testing.T) {
	defer mytest.StartTesting(t)()
	if root := os.Getenv("LOGGER_QUIT_TEST_DIR"); root != "" {
		t.Setenv("LOGGER_RUN_DIR", "")
		require.NoError(t, Init(Store(fpath.New(root).Join("main.jsonl").Raw())))
		require.NoError(t, Default().Capture())
		slog.Warn("退出时刷新捕获")
		quit.MainFinish()
		return
	}

	// 进程退出时注册的是已初始化的 logger，未完成捕获会被刷新。
	root := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestSlogQuitRegistration$")
	cmd.Env = append(os.Environ(), "LOGGER_QUIT_TEST_DIR="+root)
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "退出流程失败：%s", output)
	assert.Contains(t, string(output), "退出时刷新捕获")
	data, err := os.ReadFile(fpath.New(root).Join("latest", "main.jsonl").Raw())
	require.NoError(t, err)
	assert.Contains(t, string(data), "关闭时刷新未完成的控制台捕获")
}
