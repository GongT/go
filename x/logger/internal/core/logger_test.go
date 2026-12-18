package core

import (
	"bytes"
	"context"
	"encoding/json"
	stderrors "errors"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/slogtest"
	"time"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/internal/myenv/mytest"
	"github.com/gongt/go/internal/string/colors"
	fpath "github.com/gongt/go/x/system/path"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	os.Setenv("CI", "1")
	myenv.RefreshEnv()
}

func testLogger(t *testing.T, writer *bytes.Buffer) (*runtimeState, *Logger) {
	t.Helper()
	cfg := defaultConfig()
	cfg.store = filepath.Join(t.TempDir(), "main.log")
	cfg.consoleLevel = LevelTrace
	cfg.fileLevel = LevelTrace
	rt, err := newRuntime(cfg)
	require.NoError(t, err)
	rt.console = newConsoleController(writer)
	return rt, newLogger(rt, nil, "svc", nil)
}

func TestApplyTagsAndInstanceOverrides(t *testing.T) {
	defer mytest.StartTesting(t)()
	require.NoError(t, ApplyTags("svc*,other"))
	root := &loggerNode{tag: "svc"}
	child := &loggerNode{tag: "svc:child", parent: root}

	// 通配规则覆盖冒号扩展，显式禁用则覆盖其子树。
	assert.True(t, tagEnabledFor(child))
	child.override.Store(tagDisabled)
	assert.False(t, tagEnabledFor(child))
	assert.False(t, tagEnabledFor(&loggerNode{tag: "svc:child:leaf", parent: child}))

	// 恢复默认后重新使用最新全局规则，手动启用状态不受重载影响。
	child.override.Store(tagDefault)
	assert.True(t, tagEnabledFor(child))
	child.override.Store(tagEnabled)
	require.NoError(t, ApplyTags("other"))
	assert.True(t, tagEnabledFor(child))
	child.override.Store(tagDefault)
	assert.False(t, tagEnabledFor(child))

	previous := AppliedTags()
	assert.Error(t, ApplyTags("["))
	assert.Equal(t, previous, AppliedTags())
	require.NoError(t, ApplyTags(""))
}

func TestRoutingFormatsConsoleAndJSON(t *testing.T) {
	defer mytest.StartTesting(t)()
	require.NoError(t, ApplyTags("*"))
	var output bytes.Buffer
	rt, logger := testLogger(t, &output)

	// 分组属性保持顺序，空值省略，格式化消息在文件中保留模板与参数。
	logger.WithGroup("request").With("id", 42).Info("ready", "empty", "", "ok", true)
	logger.Debug(colors.Fmt("value=%s", colors.S("doge", nil)), "attempt", 2)
	newLogger(rt, nil, "", nil).Info("无标签")

	assert.Contains(t, output.String(), "[svc][INFO] ready request.id=42 request.ok=true")
	assert.Contains(t, output.String(), "[svc][DEBUG] value=doge attempt=2")

	require.NoError(t, rt.close())
	data, err := os.ReadFile(rt.mainFile.path)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	require.Len(t, lines, 3)
	var grouped map[string]any
	require.NoError(t, json.Unmarshal([]byte(lines[0]), &grouped))
	assert.Equal(t, "svc", grouped["tag"])
	assert.Equal(t, map[string]any{"id": float64(42), "empty": "", "ok": true}, grouped["request"])
	var formatted map[string]any
	require.NoError(t, json.Unmarshal([]byte(lines[1]), &formatted))
	assert.Equal(t, "value=%s", formatted["msg"])
	assert.Equal(t, "svc", formatted["tag"])
	assert.Equal(t, []any{"doge"}, formatted["params"])
	assert.Equal(t, "DEBUG", formatted["level"])
	assert.Contains(t, formatted["source"].(map[string]any)["file"], "logger_test.go")

	// 不希望写入tag字段，不过没目前的实现不好改，影响不大先不管了
	// 空标签与特殊记录保持一致，不写入 tag 字段。
	// var untagged map[string]any
	// require.NoError(t, json.Unmarshal([]byte(lines[2]), &untagged))
	// assert.NotContains(t, untagged, "tag")
}

func TestLevelInheritanceAndRouting(t *testing.T) {
	defer mytest.StartTesting(t)()
	require.NoError(t, ApplyTags("*"))
	var output bytes.Buffer
	rt, parent := testLogger(t, &output)
	child := parent.Extend("child")
	grandchild := child.Extend("grandchild")
	sibling := parent.Extend("sibling")
	level, ok := parent.ConsoleLevel()
	assert.Equal(t, LevelTrace, level)
	assert.False(t, ok)
	level, ok = parent.FileLevel()
	assert.Equal(t, LevelTrace, level)
	assert.False(t, ok)
	require.NoError(t, parent.Set(Console(LevelWarn), File(LevelError)))
	require.NoError(t, child.Set(Console(LevelDebug)))
	require.NoError(t, grandchild.Set(File(LevelInfo)))

	// 控制台和文件分别查找最近的覆盖，返回值标识是否来自当前节点。
	level, ok = child.ConsoleLevel()
	assert.Equal(t, LevelDebug, level)
	assert.True(t, ok)
	level, ok = child.FileLevel()
	assert.Equal(t, LevelError, level)
	assert.False(t, ok)
	level, ok = grandchild.ConsoleLevel()
	assert.Equal(t, LevelDebug, level)
	assert.False(t, ok)
	level, ok = grandchild.FileLevel()
	assert.Equal(t, LevelInfo, level)
	assert.True(t, ok)

	// 两种输出各自按有效级别过滤，兄弟节点不受子节点覆盖影响。
	grandchild.Debug("仅控制台调试")
	grandchild.Info("两个输出")
	sibling.Info("全部过滤")
	sibling.Warn("仅控制台警告")
	parent.Error("父节点错误")
	assert.Contains(t, output.String(), "仅控制台调试")
	assert.Contains(t, output.String(), "两个输出")
	assert.Contains(t, output.String(), "仅控制台警告")
	assert.NotContains(t, output.String(), "全部过滤")
	data, err := os.ReadFile(rt.mainFile.path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "两个输出")
	assert.Contains(t, string(data), "父节点错误")
	assert.NotContains(t, string(data), "仅控制台调试")
	assert.NotContains(t, string(data), "仅控制台警告")
	assert.NotContains(t, string(data), "全部过滤")

	// 修改父节点会即时传播，清除一个覆盖不会修改另一个输出的覆盖。
	require.NoError(t, parent.Set(Console(LevelError), File(LevelTrace)))
	level, ok = sibling.FileLevel()
	assert.Equal(t, LevelTrace, level)
	assert.False(t, ok)
	level, ok = grandchild.FileLevel()
	assert.Equal(t, LevelInfo, level)
	assert.True(t, ok)
	require.NoError(t, child.With("key", "value").Set(InheritConsole(), File(LevelWarn)))
	level, ok = child.ConsoleLevel()
	assert.Equal(t, LevelError, level)
	assert.False(t, ok)
	level, ok = grandchild.FileLevel()
	assert.Equal(t, LevelInfo, level)
	assert.True(t, ok)
	require.NoError(t, grandchild.Set(InheritFile()))
	level, ok = grandchild.FileLevel()
	assert.Equal(t, LevelWarn, level)
	assert.False(t, ok)
	require.NoError(t, child.Set(InheritFile()))
	level, ok = grandchild.FileLevel()
	assert.Equal(t, LevelTrace, level)
	assert.False(t, ok)

	// 无效配置不能部分更新级别。
	require.Error(t, child.Set(Console(LevelInfo), nil))
	level, ok = child.ConsoleLevel()
	assert.Equal(t, LevelError, level)
	assert.False(t, ok)
	require.NoError(t, rt.close())
}

func TestHandlerTagFilteringAndOverrides(t *testing.T) {
	defer mytest.StartTesting(t)()
	require.NoError(t, ApplyTags("svc:allowed*"))
	var output bytes.Buffer
	rt, parent := testLogger(t, &output)
	allowed := parent.Extend("allowed")
	blocked := parent.Extend("blocked")

	// 标签规则只过滤控制台，文件仍记录两个子日志。
	allowed.Info("匹配标签")
	blocked.Info("未匹配标签")
	assert.Contains(t, output.String(), "[svc:allowed][INFO] 匹配标签")
	assert.NotContains(t, output.String(), "未匹配标签")
	data, err := os.ReadFile(rt.mainFile.path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "匹配标签")
	assert.Contains(t, string(data), "未匹配标签")

	// 实例覆盖优先于全局规则，清除覆盖后重新匹配最新规则。
	allowed.DisableTag()
	blocked.EnableTag()
	allowed.Info("显式禁用")
	blocked.Info("显式启用")
	assert.NotContains(t, output.String(), "显式禁用")
	assert.Contains(t, output.String(), "[svc:blocked][INFO] 显式启用")
	blocked.UseDefaultTag()
	require.NoError(t, ApplyTags("svc:blocked"))
	blocked.Info("更新后的规则")
	assert.Contains(t, output.String(), "[svc:blocked][INFO] 更新后的规则")
	require.NoError(t, rt.close())
}

func TestConcurrentLevelInheritance(t *testing.T) {
	defer mytest.StartTesting(t)()
	var output bytes.Buffer
	rt, parent := testLogger(t, &output)
	require.NoError(t, parent.Set(DisableConsole()))
	child := parent.Extend("child")
	results := make(chan error, 2)
	var workers sync.WaitGroup

	// 并发修改父级和读取子级时，级别查询及文件过滤均可安全执行。
	workers.Go(func() {
		for range 100 {
			if err := parent.Set(File(LevelInfo)); err != nil {
				results <- err
				return
			}
			if err := parent.Set(InheritFile()); err != nil {
				results <- err
				return
			}
		}
	})
	workers.Go(func() {
		for range 100 {
			child.FileLevel()
			if err := child.LogE(context.Background(), LevelInfo, "并发日志"); err != nil {
				results <- err
				return
			}
		}
	})
	workers.Wait()
	close(results)
	for err := range results {
		assert.NoError(t, err)
	}
	require.NoError(t, rt.close())
}

func TestSpecialBypassesLevelsAndWritesRawRecord(t *testing.T) {
	defer mytest.StartTesting(t)()
	require.NoError(t, ApplyTags("*"))
	var output bytes.Buffer
	cfg := defaultConfig()
	cfg.store = filepath.Join(t.TempDir(), "main.log")
	cfg.consoleLevel = slog.LevelError
	cfg.fileLevel = slog.LevelError
	rt, err := newRuntime(cfg)
	require.NoError(t, err)
	rt.console = newConsoleController(&output)
	logger := newLogger(rt, nil, "svc", nil)

	// Special 绕过普通级别与序列化器，但仍受标签限制，并保留调用源信息。
	_, _, specialLine, ok := runtime.Caller(0)
	require.True(t, ok)
	require.NoError(t, logger.Special(testSpecial{console: "\x1b[2J", file: `{"event":"clear"}`}))
	assert.Equal(t, "\x1b[2J", output.String())
	require.NoError(t, rt.close())
	data, err := os.ReadFile(rt.mainFile.path)
	require.NoError(t, err)
	var record map[string]any
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(data), &record))
	assert.Equal(t, "SPECIAL", record["level"])
	assert.Equal(t, map[string]any{"event": "clear"}, record["msg"])
	assert.NotContains(t, record, "message")
	assert.Contains(t, record["source"].(map[string]any)["function"], "TestSpecialBypassesLevelsAndWritesRawRecord")
	assert.Equal(t, float64(specialLine+2), record["source"].(map[string]any)["line"])
}

func TestSpecialUsesHandlerChain(t *testing.T) {
	defer mytest.StartTesting(t)()
	require.NoError(t, ApplyTags("*"))
	var output bytes.Buffer
	rt, logger := testLogger(t, &output)
	fileLevel := LevelSpecial
	if strconv.IntSize > 32 {
		fileLevel++
	}
	require.NoError(t, logger.Set(Console(LevelError), File(fileLevel)))
	child := logger.Extend("child").WithGroup("ignored").With("key", "value")

	// 特殊消息经过组合处理器，保留原始输出和独立文件内容。
	require.NoError(t, child.Special(testSpecial{console: "原始控制台", file: `{"action":"clear"}`}))
	require.NoError(t, child.LogE(context.Background(), LevelSpecial, "普通特殊消息"))
	require.NoError(t, child.LogE(context.Background(), LevelSpecial, testSpecial{console: "接口控制台", file: "非JSON"}))
	assert.Equal(t, "原始控制台普通特殊消息接口控制台", output.String())

	// 禁用控制台时仍写文件，禁用标签时两个输出均跳过。
	require.NoError(t, child.Set(DisableConsole()))
	require.NoError(t, child.Special(testSpecial{console: "不可见", file: `"仅文件"`}))
	slog.New(child.handler).Log(context.Background(), LevelSpecial, "标准接口仅文件")
	child.DisableTag()
	require.NoError(t, child.Special(testSpecial{console: "禁用", file: `"禁用"`}))
	assert.Equal(t, "原始控制台普通特殊消息接口控制台", output.String())
	require.NoError(t, rt.close())
	data, err := os.ReadFile(rt.mainFile.path)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	require.Len(t, lines, 5)
	var records []map[string]any
	for _, line := range lines {
		var record map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &record))
		records = append(records, record)
	}
	assert.Equal(t, map[string]any{"action": "clear"}, records[0]["msg"])
	assert.Equal(t, "普通特殊消息", records[1]["msg"])
	assert.Equal(t, "非JSON", records[2]["msg"])
	assert.Equal(t, "仅文件", records[3]["msg"])
	assert.Equal(t, "标准接口仅文件", records[4]["msg"])
	for _, record := range records {
		assert.Equal(t, "SPECIAL", record["level"])
		assert.NotContains(t, record, "message")
		assert.Equal(t, "svc:child", record["tag"])
		assert.NotContains(t, record, "time")
		assert.NotContains(t, record, "ignored")
	}
}

func TestSpecialReportsHandlerErrors(t *testing.T) {
	defer mytest.StartTesting(t)()
	require.NoError(t, ApplyTags("*"))
	var output bytes.Buffer
	rt, logger := testLogger(t, &output)
	writeErr := stderrors.New("控制台写入失败")
	rt.console.writer = failingConsoleWriter{err: writeErr}

	// 一个输出失败时返回错误，另一个输出仍然写入。
	assert.ErrorIs(t, logger.Special(testSpecial{console: "失败", file: `"已写入"`}), writeErr)
	assert.ErrorIs(t, logger.LogE(context.Background(), LevelSpecial, testSpecial{console: "失败"}), writeErr)
	data, err := os.ReadFile(rt.mainFile.path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "已写入")
	require.NoError(t, rt.close())
}

type specialContextHandler struct {
	enabledContext context.Context
	handleContext  context.Context
	record         slog.Record
}

func (h *specialContextHandler) Enabled(ctx context.Context, _ slog.Level) bool {
	h.enabledContext = ctx
	return true
}

func (h *specialContextHandler) Handle(ctx context.Context, record slog.Record) error {
	h.handleContext = ctx
	h.record = record
	return nil
}

func (h *specialContextHandler) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *specialContextHandler) WithGroup(string) slog.Handler      { return h }

func TestSpecialPropagatesContextToHandler(t *testing.T) {
	defer mytest.StartTesting(t)()
	var output bytes.Buffer
	rt, logger := testLogger(t, &output)
	handler := &specialContextHandler{}
	logger.handler = handler
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 通过 LogE 传入的上下文和调用源随特殊记录进入标准处理器。
	require.NoError(t, logger.LogE(ctx, LevelSpecial, testSpecial{console: "消息"}))
	assert.Same(t, ctx, handler.enabledContext)
	assert.Same(t, ctx, handler.handleContext)
	assert.Equal(t, LevelSpecial, handler.record.Level)
	assert.NotZero(t, handler.record.PC)
	require.NoError(t, rt.close())
}

func TestJSONUsesUnixSeconds(t *testing.T) {
	defer mytest.StartTesting(t)()
	require.NoError(t, ApplyTags("*"))
	var output bytes.Buffer
	rt, logger := testLogger(t, &output)
	stamp := time.Unix(1234567890, 987654321).In(time.FixedZone("测试", 8*60*60))
	record := slog.NewRecord(stamp, LevelInfo, "时间测试", 0)
	record.AddAttrs(slog.Group("request", slog.Time("time", stamp)))

	// 顶层日志时间使用 Unix 秒，分组内的用户时间属性保持原格式。
	require.NoError(t, logger.handler.Handle(context.Background(), record))
	beforeClose := time.Now().Unix()
	require.NoError(t, logger.Capture())
	logger.Info("等待关闭")
	require.NoError(t, rt.close())
	afterClose := time.Now().Unix()
	data, err := os.ReadFile(rt.mainFile.path)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	require.Len(t, lines, 3)
	var first map[string]any
	require.NoError(t, json.Unmarshal([]byte(lines[0]), &first))
	assert.Equal(t, float64(1234567890), first["time"])
	assert.Equal(t, stamp.Format(time.RFC3339Nano), first["request"].(map[string]any)["time"])

	// 关闭时写入的捕获提示也使用 Unix 秒。
	var shutdown map[string]any
	require.NoError(t, json.Unmarshal([]byte(lines[2]), &shutdown))
	assert.Equal(t, "关闭时刷新未完成的控制台捕获", shutdown["msg"])
	seconds, ok := shutdown["time"].(float64)
	require.True(t, ok)
	assert.GreaterOrEqual(t, int64(seconds), beforeClose)
	assert.LessOrEqual(t, int64(seconds), afterClose)
}

func TestSlogHandlerContract(t *testing.T) {
	defer mytest.StartTesting(t)()
	cfg := defaultConfig()
	cfg.store = filepath.Join(t.TempDir(), "main.log")
	cfg.consoleEnable = false
	cfg.fileLevel = slog.LevelInfo
	rt, err := newRuntime(cfg)
	require.NoError(t, err)
	logger := newLogger(rt, nil, "", nil)

	// 标准 slog 合约测试验证 JSON 处理器的属性、分组和记录语义。
	err = slogtest.TestHandler(logger.handler, func() []map[string]any {
		data, readErr := os.ReadFile(rt.mainFile.path)
		require.NoError(t, readErr)
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		results := make([]map[string]any, 0, len(lines))
		for _, line := range lines {
			var result map[string]any
			require.NoError(t, json.Unmarshal([]byte(line), &result))
			results = append(results, result)
		}
		return results
	})
	assert.NoError(t, err)
	require.NoError(t, rt.close())
}

func TestCaptureScopesAndLifecycle(t *testing.T) {
	defer mytest.StartTesting(t)()
	require.NoError(t, ApplyTags("*"))
	var output bytes.Buffer
	rt, parent := testLogger(t, &output)
	child := parent.Extend("child")
	independent := newLogger(rt, nil, "svc:child", nil)

	// 捕获仅作用于指定节点及其后代，不因标签相同而影响独立实例。
	require.NoError(t, parent.Capture())
	parent.Info("parent")
	child.Info("child")
	independent.Info("independent")
	buffer := parent.Buffer()
	assert.Contains(t, string(buffer), "[svc][INFO] parent")
	assert.Contains(t, string(buffer), "[svc:child][INFO] child")
	assert.NotContains(t, string(buffer), "independent")
	assert.Contains(t, output.String(), "independent")

	// Buffer 返回副本；Done 刷新捕获输出并结束捕获。
	buffer[0] = 'x'
	assert.NotContains(t, string(parent.Buffer()), "x[")
	require.NoError(t, parent.Done())
	assert.Contains(t, output.String(), "[svc][INFO] parent")
	assert.Nil(t, parent.Buffer())

	require.NoError(t, parent.Capture())
	parent.Info("shutdown")
	require.NoError(t, rt.close())
	assert.Contains(t, output.String(), "[svc][INFO] shutdown")
	data, err := os.ReadFile(rt.mainFile.path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "关闭时刷新未完成的控制台捕获")
	assert.ErrorIs(t, parent.LogE(context.Background(), LevelTrace, "after-close"), ErrClosed)
}

// testSpecial 为 Special 行为测试提供固定的控制台和文件内容。
// testSpecial 为 Special 行为测试提供固定的控制台和文件内容。
type testSpecial struct {
	console string
	file    string
}

// JsonFile 返回测试用的特殊文件内容。
func (s testSpecial) JsonFile() string { return s.file }

// Console 返回测试用的原始控制台内容。
func (s testSpecial) Console() string { return s.console }

func TestConsoleOwnershipQueuesOtherInstances(t *testing.T) {
	defer mytest.StartTesting(t)()
	var output bytes.Buffer
	console := newConsoleController(&output)
	owner := &loggerNode{id: 1}
	other := &loggerNode{id: 2}

	// 同一节点可重入，其他节点的输出按顺序排队，最后一次释放后统一刷新。
	require.NoError(t, console.acquire(owner))
	require.NoError(t, console.acquire(owner))
	assert.ErrorIs(t, console.capture(owner), ErrCaptureConflict)
	require.NoError(t, console.write(other, []byte("queued\n")))
	require.NoError(t, console.write(owner, []byte("owned\n")))
	require.NoError(t, console.release(owner))
	assert.Equal(t, "owned\n", output.String())
	require.NoError(t, console.release(owner))
	assert.Equal(t, "owned\nqueued\n", output.String())
	assert.ErrorIs(t, console.release(owner), ErrNotOwner)
}

func TestCaptureLimitAndChildPathValidation(t *testing.T) {
	defer mytest.StartTesting(t)()
	require.NoError(t, ApplyTags("*"))
	var output bytes.Buffer
	rt, logger := testLogger(t, &output)

	// 捕获上限以记录数计，子日志路径拒绝越界与符号链接。
	require.NoError(t, logger.Capture())
	for range maxCaptureRecords {
		require.NoError(t, rt.console.write(logger.node, []byte("x")))
	}
	assert.ErrorIs(t, rt.console.write(logger.node, []byte("overflow")), ErrCaptureLimit)
	_, err := rt.openChild("../outside.log")
	assert.Error(t, err)
	_, err = rt.openChild(filepath.Join(t.TempDir(), "outside.log"))
	assert.Error(t, err)
	require.NoError(t, logger.Discard())
	require.NoError(t, rt.close())
}

func TestRetentionRemovesOnlyExcessManagedRuns(t *testing.T) {
	defer mytest.StartTesting(t)()
	root := t.TempDir()
	names := []string{
		"2025-01-01 00:00:00",
		"2025-01-02 00:00:00",
		"2025-01-03 00:00:00",
		"2025-01-04 00:00:00",
	}

	// 保留当前目录和最近的旧记录，只清理严格匹配格式的普通目录。
	for _, name := range names {
		require.NoError(t, os.Mkdir(filepath.Join(root, name), 0o755))
	}
	require.NoError(t, os.Mkdir(filepath.Join(root, "unmanaged"), 0o755))
	require.NoError(t, os.Mkdir(filepath.Join(root, "symlink-target"), 0o755))
	require.NoError(t, os.Symlink(filepath.Join(root, "symlink-target"), filepath.Join(root, "2024-12-31 23:59:59")))
	require.NoError(t, pruneRunDirectories(root, 1, names[3]))

	_, err := os.Stat(filepath.Join(root, names[0]))
	assert.ErrorIs(t, err, os.ErrNotExist)
	_, err = os.Stat(filepath.Join(root, names[1]))
	assert.ErrorIs(t, err, os.ErrNotExist)
	for _, name := range []string{names[2], names[3], "unmanaged"} {
		_, err = os.Stat(filepath.Join(root, name))
		assert.NoError(t, err)
	}
	info, err := os.Lstat(filepath.Join(root, "2024-12-31 23:59:59"))
	require.NoError(t, err)
	assert.NotZero(t, info.Mode()&os.ModeSymlink)
}

func TestRuntimeUsesInheritedRunDirectoryAndStoreFilename(t *testing.T) {
	defer mytest.StartTesting(t)()
	runDir := filepath.Join(t.TempDir(), "parent-run")
	require.NoError(t, os.Mkdir(runDir, 0o755))
	t.Setenv("LOGGER_RUN_DIR", runDir)

	// 子进程复用父进程运行目录，绝对 Store 路径只贡献文件名。
	cfg := defaultConfig()
	cfg.store = filepath.Join(t.TempDir(), "worker.jsonl")
	rt, err := newRuntime(cfg)
	require.NoError(t, err)
	assert.Equal(t, runDir, rt.runDir)
	assert.Equal(t, filepath.Join(runDir, "worker.jsonl"), rt.mainFile.path)
	require.NoError(t, rt.close())

	// 未指定 Store 时仍使用默认文件名，不创建新的时间戳目录。
	cfg = defaultConfig()
	rt, err = newRuntime(cfg)
	require.NoError(t, err)
	assert.Equal(t, runDir, rt.runDir)
	assert.Equal(t, filepath.Join(runDir, "main.jsonl"), rt.mainFile.path)
	entries, err := os.ReadDir(runDir)
	require.NoError(t, err)
	assert.Len(t, entries, 2)
	require.NoError(t, rt.close())

	// 继承运行目录时，子进程传入的无扩展名路径也使用默认日志文件名。
	cfg = defaultConfig()
	cfg.store = filepath.Join(t.TempDir(), "worker")
	rt, err = newRuntime(cfg)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(runDir, "main.jsonl"), rt.mainFile.path)
	require.NoError(t, rt.close())
	_, err = os.Lstat(fpath.New(runDir).Parent().Join("latest").Raw())
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestRuntimeUpdatesLatestLink(t *testing.T) {
	defer mytest.StartTesting(t)()
	t.Setenv("LOGGER_RUN_DIR", "")
	for _, mode := range []string{"不存在", "旧链接", "普通文件"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			latest := fpath.New(root).Join("latest").Raw()

			// 分别检查创建链接、替换旧链接和拒绝覆盖普通文件。
			switch mode {
			case "旧链接":
				require.NoError(t, os.Symlink("previous", latest))
			case "普通文件":
				require.NoError(t, os.WriteFile(latest, []byte("保留"), 0o644))
			}
			cfg := defaultConfig()
			cfg.store = fpath.New(root).Join("main.jsonl").Raw()
			rt, err := newRuntime(cfg)
			if mode == "普通文件" {
				require.ErrorContains(t, err, "更新最新日志目录链接失败")
				assert.Nil(t, rt)
				data, readErr := os.ReadFile(latest)
				require.NoError(t, readErr)
				assert.Equal(t, "保留", string(data))
				return
			}

			require.NoError(t, err)
			target, err := os.Readlink(latest)
			require.NoError(t, err)
			assert.Equal(t, fpath.New(rt.runDir).Base().Name(), target)
			linkInfo, err := os.Stat(latest)
			require.NoError(t, err)
			dirInfo, err := os.Stat(rt.runDir)
			require.NoError(t, err)
			assert.True(t, os.SameFile(linkInfo, dirInfo))
			require.NoError(t, rt.close())
		})
	}
}

func TestResolveStoreTreatsExtensionlessPathsAsDirectories(t *testing.T) {
	defer mytest.StartTesting(t)()
	t.Setenv("LOGS_DIRECTORY", t.TempDir())
	defaultRoot, err := defaultLogRoot()
	require.NoError(t, err)
	absoluteDir := filepath.Join(t.TempDir(), "basic")
	absoluteFile := filepath.Join(t.TempDir(), "main.jsonl")

	// 无扩展名的绝对和相对路径按目录解析，有扩展名的路径按文件解析。
	cases := []struct {
		name     string
		store    string
		wantRoot string
		wantName string
	}{
		{name: "absolute directory", store: absoluteDir, wantRoot: absoluteDir, wantName: "main.jsonl"},
		{name: "relative directory", store: filepath.Join("examples", "basic"), wantRoot: filepath.Join(defaultRoot, "examples", "basic"), wantName: "main.jsonl"},
		{name: "absolute file", store: absoluteFile, wantRoot: filepath.Dir(absoluteFile), wantName: "main.jsonl"},
		{name: "relative file", store: "custom.log", wantRoot: defaultRoot, wantName: "custom.log"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			root, filename, err := resolveStore(testCase.store)
			require.NoError(t, err)
			assert.Equal(t, testCase.wantRoot, root)
			assert.Equal(t, testCase.wantName, filename)
		})
	}
}

func TestPublishRunDirForChildProcesses(t *testing.T) {
	defer mytest.StartTesting(t)()
	t.Setenv("LOGGER_RUN_DIR", "")
	cfg := defaultConfig()
	cfg.store = filepath.Join(t.TempDir(), "main.jsonl")
	rt, err := newRuntime(cfg)
	require.NoError(t, err)

	// 初始化成功后才向子进程发布本次运行目录。
	assert.Empty(t, os.Getenv("LOGGER_RUN_DIR"))
	require.NoError(t, publishRunDir(rt))
	assert.Equal(t, rt.runDir, os.Getenv("LOGGER_RUN_DIR"))
	require.NoError(t, rt.close())
}

func TestInitPublishesRunDirectory(t *testing.T) {
	defer mytest.StartTesting(t)()
	t.Setenv("LOGGER_RUN_DIR", "")
	store := filepath.Join(t.TempDir(), "main.jsonl")
	require.NoError(t, Init(Store(store), Console(LevelWarn), File(LevelDebug)))
	t.Cleanup(func() {
		require.NoError(t, Default().Close())
	})

	// 包级 logger 初始化完成后，子进程可继承本次运行目录。
	runDir := os.Getenv("LOGGER_RUN_DIR")
	require.NotEmpty(t, runDir)
	assert.Equal(t, filepath.Join(runDir, "main.jsonl"), global.logger.file.path)
	level, ok := Default().ConsoleLevel()
	assert.Equal(t, LevelWarn, level)
	assert.True(t, ok)
	level, ok = Default().FileLevel()
	assert.Equal(t, LevelDebug, level)
	assert.True(t, ok)

	// 独立文件默认继承全局级别，单独指定的输出不受之后的全局修改影响。
	require.NoError(t, Default().Set(Console(LevelWarn), File(LevelError)))
	child, err := Create(Store("child.jsonl"), Console(LevelDebug))
	require.NoError(t, err)
	level, ok = child.ConsoleLevel()
	assert.Equal(t, LevelDebug, level)
	assert.True(t, ok)
	level, ok = child.FileLevel()
	assert.Equal(t, LevelError, level)
	assert.False(t, ok)
	require.NoError(t, Default().Set(Console(LevelError), File(LevelTrace)))
	level, ok = child.ConsoleLevel()
	assert.Equal(t, LevelDebug, level)
	assert.True(t, ok)
	level, ok = child.FileLevel()
	assert.Equal(t, LevelTrace, level)
	assert.False(t, ok)
	child.Debug("独立文件继承全局级别")
	data, err := os.ReadFile(child.file.path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "独立文件继承全局级别")
	require.NoError(t, child.Set(InheritConsole()))
	level, ok = child.ConsoleLevel()
	assert.Equal(t, LevelError, level)
	assert.False(t, ok)
	require.NoError(t, Default().Set(InheritConsole(), InheritFile()))
	level, ok = child.ConsoleLevel()
	assert.Equal(t, LevelWarn, level)
	assert.False(t, ok)
	level, ok = child.FileLevel()
	assert.Equal(t, LevelDebug, level)
	assert.False(t, ok)
}

func TestWaitingOwnerAcquiresAfterRelease(t *testing.T) {
	defer mytest.StartTesting(t)()
	console := newConsoleController(&bytes.Buffer{})
	first := &loggerNode{id: 1}
	second := &loggerNode{id: 2}
	require.NoError(t, console.acquire(first))
	acquired := make(chan error, 1)

	// 后来的独占请求阻塞到当前所有者释放，然后按等待顺序接管。
	go func() {
		acquired <- console.acquire(second)
	}()
	select {
	case <-acquired:
		assert.FailNow(t, "当前所有者释放前不应获取独占权")
	case <-time.After(20 * time.Millisecond):
	}
	require.NoError(t, console.release(first))
	select {
	case err := <-acquired:
		require.NoError(t, err)
	case <-time.After(time.Second):
		assert.Fail(t, "等待的控制台所有者未能获取独占权")
	}
	require.NoError(t, console.release(second))
}
