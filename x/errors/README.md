# 超级无敌牛逼错误包

此程序库提供一系列错误处理的工具，扩展标准库的错误处理能力

特性:
* 所有错误对象都带有栈信息
* 与标准库非常相似的Wrap链，使用`fmt.Errorf("%w", err)`也不影响输出栈信息
* 支持与[gitlab.com/tozd/go/errors](https://gitlab.com/tozd/go/errors)相同的附加数据协议
* 提供一个紧凑的CLI错误输出方法
* 通过`Details`实现与JavaScript中的`Error.cause`类似的功能    
    > 注意: 此cause和go社区标准中的Cause()完全无关！
	>
	> 为避免歧义，本库中不使用、不兼容Cause()方法，仅使用新标准库`Unwrap()`一种方法实现错误链
	>
	> 使用“reason”作为Details中的键

## API

<!-- TODO -->

### 细节

包装层级，在理想条件下，每一级应是带有自身数据+上级指针的结构体，实际实现时难以完全做到这一点，存在很多任意两者两两组合的情况。

例如有 `func EnsureStack(err error) StackTrace`，但传入的错误对象已有Unwrap()方法，在 EnsureStack 中就必须先判断是否已有栈信息，也就是需要先尝试调用Unwrap()，避免覆盖。

1. 任意类型的错误对象，一定实现内置 error 接口，具有 Error() 方法
1. 带有 StackTrace() 方法的对象，可提供栈信息
1. 带有 Unwrap() 方法的一系列对象，形成错误链，可返回一个或多个错误，形成树形结构
1. 带有 Details() 方法的对象

##### 关于 Reason 与 Unwrap

- `reason`机制通常表达**处理一个错误时，产生了另一个错误**
- `Unwrap()`方法兼容标准库的错误链，用于反复描述同一个错误，例如`下载文件失败: 文件写入失败: 权限不足`，真正的错误只有权限不足，其他都是给用户看的上下文信息。

##### 关于 Separatable

- `Separatable`接口用于表示一个错误对象由多个错误合并而成，通过`Unwrap()`方法可以获取所有子错误。
- 典型场景是`多次重试失败`、`依次尝试多个fallback均失败`，例如
	- 将dump文件写入 /path/to/dump 失败
	- 再尝试写入 /path/to/another/location 失败
	- 两个错误适合使用Separatable接口合并
- 不希望使用的情况是，多个错误的目标任务不同，例如：
	- 尝试写入文件，发现权限不足
	- 再尝试获取权限，再次失败
	- 这应该是 Reason 机制，而非 Separatable 机制，因为第二次错误*是为了解决第一次错误*而产生的


<!--

## 创建错误对象

#### 常用方法

| 方法 | 对应操作 | 说明 |
|---|----|-----|
| `NewAnonymous(...)` | `errors.New(fmt.Sprintf(...))` | 创建一个匿名错误对象 |
| `var tmpl = NewTemplate("failed to do %s")` <br> `tmpl.Instance("something")` | `var FsErr = errors.New("failed");` <br> `fmt.Errorf(FsErr, "something")` | 创建一个模板错误对象（并实例化） |
| `Extend(err, msg, ...)` <br> `ExtendTrace(...)` | `fmt.Errorf("msg: %w", err, ...)` | 给错误添加上下文（Wrap核心机制） |
| `Join(errs...)` <br> `Concat(errs, msg, ...)` | `errors.Join(errs...)` | 将多个错误对象合并为一个 |

#### 其他

| 方法 |  说明 |
|---|----|
| `Ensure(err)` | 确保err是本库中的类型，如果不是则创建一个 |
| `EnsureTrace(err)` | 和`Ensure(err)`类似，但只在err没有`StackTrace`的时候才创建 |
| `GetStackTrace(err)` | 获取错误对象的栈信息，如果没有则返回nil |
| `Unjoin(err)` | 如果err是Join类型，则返回所有子错误，否则返回nil |
| `IterateErrorStack(err)` | 迭代错误对象的栈信息，返回`runtime.Frame`类型的迭代器 |

#### 附加数据

| 方法 |  说明 |
|---|----|
| `SetDetail(err, key, value)` | 设置一个key-value |
| `SetDetails(err, map[string]any)` | maps.Copy |
| `WithDetails(err, key1, value1, key2, value2...)` | 设置多个key-value，和`tozd/errors`相同API |
| `GetDetails(err)` | 获取所有附加数据，返回map |
| `GetReason(err)` | 获取附加数据中的`reason`字段，返回error类型 |
| `GetCode(err)` | 获取附加数据中的`code`字段，返回int类型 |

其中 `SetDetail(s)`、`WithDetails` 也作为`Err`类型的方法使用。

#### 递归

- 大部分**用于读取的**函数式API都是递归的，例如 GetStackTrace、GetDetails 等
- 对象上的方法则全都是仅读写自身
- Unjoin是例外，它仅仅简单对err对象调用Unwrap

#### 模板错误与errors.Is

模板错误对象在使用`errors.Is`判断时会被识别为其模板类型。例如:

```go
FailedDoError := errors.NewTemplate("failed to do %s")
err := errors.NewInstance(FailedDoError, "something")
// 或者 err := FailedDoError.New("something")
if errors.Is(err, FailedDoError) {
    fmt.Println("err is instance of FailedDoError")
}
```

-->
