# logger

`github.com/gongt/go/x/logger` 是基于 Go `log/slog` 的结构化日志包，支持彩色控制台输出、JSON Lines 文件、标签过滤、子日志、控制台捕获和独占控制。

## 快速开始

```go
package main

import (
	"log/slog"

	"github.com/gongt/go/x/logger"
	"github.com/gongt/go/internal/string/colors"
)

func main() {
	if err := logger.Init(
		logger.Store("/var/log/my-app/main.jsonl"),
		logger.Tag("main"),
		logger.Console(slog.LevelWarn),
		logger.File(slog.LevelDebug),
		logger.Retain(10),
	); err != nil {
		panic(err)
	}
	defer logger.Close()

	logger.Info("服务启动", "port", 8080)
	slog.Info("标准 slog 使用相同配置", "port", 8080)
	httpLog := logger.Extend("http")
	httpLog.Debug(colors.Fmt("收到 %s 请求", "GET"), "path", "/health")
	httpLog.Warn("请求状态异常", slog.Int("status", 503))
}
```

包级函数操作 `Default()` 返回的默认日志实例。必须在首次调用本包日志函数或 `Default` 前调用 `Init`，才能让 `slog.Debug`、`slog.Info` 等标准包级函数使用本日志库。成功的 `Init` 会调用 `slog.SetDefault`；如果先调用本包函数或 `Default`，默认实例会按默认设置懒初始化，但不会修改 slog 默认实例，之后再调用 `Init` 会得到 `ErrAlreadyInit`。

初始化后，标准 slog 包级函数使用默认实例的标签、级别和控制台捕获；`slog.With`、`WithGroup` 只添加属性或分组，不创建子标签。`slog.SetDefault` 也会将标准 `log` 包的默认输出接入日志处理器；初始化前保存的 `*slog.Logger` 不会自动切换。关闭后不恢复之前的 slog 默认实例。

默认控制台最低级别为 `INFO`，详细文件最低级别为 `DEBUG`，默认保留 20 个旧运行目录。`ConsoleEnabled(false)` 或 `DisableConsole()` 可禁用控制台输出；使用 `Set` 可以动态调整控制台/文件级别和控制台启用状态：

```go
if err := logger.Set(logger.Console(slog.LevelInfo), logger.File(slog.LevelWarn)); err != nil {
	panic(err)
}
```

路径、标签和保留策略只能在初始化时设置。本包便捷日志方法与标准 slog 方法一样，不返回或保存写入错误；如需处理错误，可使用 `LogE` 或 `LogAttrs`。懒初始化失败时，有错误返回值的包级入口会返回初始化错误；`Default` 和其他无错误返回值的入口会触发 panic。

## 日志目录和子日志

主日志默认为 `main.jsonl`。未指定 `Store` 时，Linux 使用 `LOGS_DIRECTORY` 的首个冒号分隔项作为根目录；未设置该变量时，使用可执行文件所在目录下的 `logs`。`LOGS_DIRECTORY` 的首项必须是绝对路径。

- `Store` 路径最后一段没有扩展名时按目录处理，自动使用 `main.jsonl`；例如 `/var/log/my-app` 会在该目录下创建运行目录。
- 路径最后一段有扩展名时按文件处理，文件所在目录作为根目录，文件名用于本次运行的主日志；相对文件路径只接受单个文件名。
- 主日志或子日志文件以 `.gz` 结尾时自动使用 gzip 压缩，每条写入都是完整的 gzip 数据段，支持追加及写入期间读取；追加目标应是有效的 gzip 文件。
- 相对目录路径会相对于默认日志根目录解析，且不能越出该目录。
- 每次运行在根目录下创建 `0000-00-00 00:00:00` 格式的目录。
- 创建运行目录时，根目录下的 `latest` 符号链接指向该目录；已有符号链接会更新，若 `latest` 是其他类型则初始化失败。复用 `LOGGER_RUN_DIR` 时不更新链接。
- 时间戳目录冲突会返回错误，不会覆盖或自动改名。
- `Retain(n)` 保留最近的 `n` 个旧运行目录，并始终保留本次运行目录。只清理名称符合精确时间戳格式的普通目录，不清理符号链接或其他目录。
- logger 初始化成功后会设置 `LOGGER_RUN_DIR`。继承该变量的子进程复用相同运行目录，不再创建新的时间戳目录；子进程的 `Store` 仍决定日志文件名，绝对路径只取其文件名，未指定时使用 `main.jsonl`。

用 `Create` 创建独立子日志。它使用当前运行目录，但拥有自己的文件和标签，可分别覆盖控制台和文件级别：

```go
requestLog, err := logger.Create(
	logger.Store("request/request.jsonl"),
	logger.Tag("request"),
	logger.Console(slog.LevelWarn),
	logger.File(slog.LevelDebug),
)
if err != nil {
	panic(err)
}
requestLog.Info("请求完成", "status", 200)
```

子日志必须指定运行目录内的相对文件路径；不接受绝对路径、路径遍历、符号链接或空路径。`Create` 的日志实例和默认实例相互独立，但共享运行时和资源生命周期。调用任一实例的 `Close` 都会关闭整个共享运行时及其所有日志文件。

`Extend(tag)` 用于创建同一日志文件下的层级日志。子标签以冒号拼接，例如 `main:http`；冒号只是普通标签字符。扩展关系按实例身份记录，标签相同的独立实例不会互相影响。

## 级别、消息和属性

控制台和文件级别分别继承：未设置自身级别时，`Extend` 创建的日志使用最近父级的对应级别，`Create` 创建的日志使用包级默认日志的对应级别；最终回退到初始化时的全局级别。父级的动态修改会立即影响未覆盖该级别的后代，不影响已覆盖的后代。`Create` 只继承级别，不继承默认日志的标签或捕获范围。

`ConsoleLevel()` 和 `FileLevel()` 返回当前生效级别及 `ok`，`ok` 为 `true` 表示该级别由当前实例设置。使用 `Set(Console(...))` 或 `Set(File(...))` 分别设置覆盖；`Set(InheritConsole())` 或 `Set(InheritFile())` 清除对应覆盖并重新继承。`With` 和 `WithGroup` 创建的日志与原实例共享级别覆盖。

可用方法为 `Trace`、`Debug`、`Info`、`Warn`、`Error`，以及对应的 `*Context` 方法。`LevelTrace` 是低于 `slog.LevelDebug` 的跟踪级别；`LevelSpecial` 用于特殊消息。`Enabled(ctx, level)` 可检查指定级别是否会进入任一输出目标。`Log(ctx, level, message, args...)` 和 `LogAttrs(ctx, level, message, attrs...)` 提供通用结构化写入。

普通消息支持 `string`、`colors.ColorString`、`fmt.Stringer` 和 `colors.FormatterRecord`。使用 `LogE` 或 `LogAttrs` 时，不支持的消息类型会返回错误；便捷日志方法不会返回或保存该错误。属性使用 `slog` 的键值对或 `slog.Attr`：

```go
requestLog.With("request_id", "abc").WithGroup("http").Info(
	"响应完成",
	"status", 200,
	"duration_ms", 12,
)
```

控制台输出格式为 `[tag][LEVEL] message key=value`；空标签时省略标签部分。终端颜色可用时，`ColorString` 消息可以保留颜色；文件输出始终保存单色值。颜色值作为结构化属性时，通过 `slog.LogValuer` 输出纯文本。普通文件输出使用 JSON Lines，`time` 是 Unix 秒时间戳（整数），并附带级别和调用源；非空标签写入顶层 `tag` 字段。与标准 slog 一样，用户属性使用相同键时可能产生重复 JSON 键。顶层用户属性中同名的时间值也会转换为 Unix 秒，分组内的时间属性不受影响。

普通日志的标签过滤只作用于控制台，详细文件只受文件级别控制；`Special` 的控制台和文件输出都受标签过滤。`DEBUG` 是逗号分隔的通配规则，支持 `path.Match` 的 `*`、`?` 和字符组语法。`ApplyTags(value)` 可在运行时替换整组规则，`AppliedTags()` 返回当前值，`IsEnabled(tag)` 检查指定标签。

`EnableTag` 和 `DisableTag` 为当前实例及其后代设置手动覆盖；最近的实例覆盖优先，手动状态不会被 `ApplyTags` 改变。调用 `UseDefaultTag` 会清除当前实例的覆盖，使它重新采用全局规则。
默认日志实例在初始化时显式启用标签，此覆盖也会影响通过 `Extend` 创建的子实例；子实例仍可单独覆盖。

## 控制台捕获和独占

捕获只影响控制台输出，不延迟详细文件写入。`Capture` 捕获当前节点及其后代；独立创建且标签相同的日志不受影响。

```go
if err := requestLog.Capture(); err != nil {
	panic(err)
}
requestLog.Info("暂存的控制台记录")
snapshot := requestLog.Buffer() // 返回独立的 []byte 副本，不清空缓冲
_ = snapshot
if err := requestLog.Done(); err != nil {
	panic(err)
}
```

每个捕获节点最多保存 1000 条控制台记录；达到上限后写入会显式返回 `ErrCaptureLimit`，不静默丢弃。`Clear` 清空当前缓冲，`Discard` 丢弃缓冲并结束捕获；未启用捕获时 `Buffer` 返回 `nil`。关闭运行时时会刷新未完成的捕获，并向主日志写入提示记录。

`Acquire` 获取控制台独占权，同一实例可重入；其他实例的控制台输出会排队，并在最终 `Release` 时按序刷新。文件输出不受独占影响。捕获和独占在相交的实例层级范围内互斥。返回 `error` 的操作都应由调用方检查。

## 特殊消息

`Special` 不经过普通级别过滤、消息格式化或属性处理，但仍受标签规则控制。控制台内容原样写出；非空 `JsonFile` 内容作为特殊 JSON Lines 记录写入实例的日志文件：

```go
type screenMessage struct{}

func (screenMessage) Console() string { return "\x1b[2J" }
func (screenMessage) JsonFile() string { return `{"event":"screen_cleared"}` }

func clearScreen(requestLog *logger.Logger) error {
	return requestLog.Special(screenMessage{})
}
```

有效 JSON 会嵌入特殊记录的 `msg` 字段；无效 JSON 会作为普通字符串保存。文件记录包含标签和调用源，不包含时间字段。特殊消息通过普通 handler 分发；也可使用 `Log` 或标准 `slog.Log` 传入 `LevelSpecial` 和字符串，此时字符串原样写入控制台，并作为文件消息（空字符串不写文件）；附加属性会被忽略。本包的 `Log`/`LogE` 也接受 `SpecialMessage`，分别使用其控制台和文件内容。

## 错误和关闭

`Init`、`Create`、`Set`、`Capture`、`Done`、`Discard`、`Acquire`、`Release`、`Special`、`LogE`、`LogAttrs` 和 `Close` 等资源或显式写入操作返回 `error`。`ErrClosed` 表示运行时已经开始关闭；重复调用 `Init` 返回 `ErrAlreadyInit`。关闭是幂等的，关闭期间产生的资源错误会返回给调用方。

当前只实现控制台和 JSON Lines 文件输出；systemd journal 尚未实现。实现只依赖标准库、第三方库，以及以下仓库内包：

- `github.com/gongt/go/x/types[/*]`
- `github.com/gongt/go/x/system/terminal`
- `github.com/gongt/go/x/errors[/*]`
- `github.com/gongt/go/x/system/path`
- `github.com/gongt/go/x/system/fsys`
- `github.com/gongt/go/internal/myenv`

测试使用 `defer mytest.StartTesting(t)()`。

## 示例

运行以下命令可分别查看基础用法、控制台捕获、子日志和标签过滤：

```shell
go run ./x/logger/examples basic
go run ./x/logger/examples capture
go run ./x/logger/examples child
go run ./x/logger/examples tag
```

示例源码位于 `x/logger/examples/`，每种用法各有一个文件，由 `main.go` 根据参数选择运行。日志写入 `/tmp/logger-examples/` 下对应示例的目录；捕获示例会先打印缓冲内容，再将其刷新到控制台。
