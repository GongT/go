# Project Instruction

This repository is my Go monorepo project, contains multiple Go packages and CLI tools.

## Scope

- Applies to all Go source files in this repository.
- Prefer consistency with existing repository architecture, naming, and package boundaries.

## Language And Version Rules

- Treat Go as the default implementation language unless the task explicitly requires another language.
- Prefer modern (newest, not limited to current version) Go syntax and standard-library capabilities. Never write any code for backward compatibility.
- When multiple approaches are valid, choose the clearer and more idiomatic modern Go approach.
- Use `require` and `assert` in `github.com/stretchr/testify` for testing, avoid directly calling `t.Xxx`.
	- Add `defer mytest.StartTesting(t)()` statement at the beginning of each Test function.
	- Use same package name for test files as the package being tested, not `<package>_test`.

## Error Message Localization, Comments

- Write code comments in Simplified Chinese.
- Write developer-facing and user-facing and testing error messages in Simplified Chinese.
- Always write comments in test file, explaining the purpose for each block of test (not every assert).
- Do not write useless comments like `// 处理错误`, `// 检查arg参数是否为nil`
- Describe implemented behavior rather than listing absent or unimplemented features. Keep important behavioral constraints, safety information, and explanations for intentionally ignored errors.
	- When the user asked you to remove some logic or you delete unused code, never write comment about that deletion or movement, comments should looks like the code has never been edited.
	- Describe the code, not the modifications.
- Package public APIs should have one line description, argument and return value description. for example:
	```go
	// ExampleFunction 一行简短说明
	//
	// 如果函数非常复杂，在此说明
	//   - arg1: 复杂参数说明
	//
	// 返回文件是否存在
	func ExampleFunction(arg1 some_type, override bool) (bool, error) {}
	```
	private APIs may not require the same level of documentation as public APIs.
- Keep logging and error text concise, actionable, and context-rich.
- Do not translate or modify third-party error strings when wrapping; preserve original errors with `%w` and add Chinese context around them. Never use `%s` or `%v` for errors.
- But never use non-ansi characters in identifiers.

## Misc

- Always return errors when they occur, either wrap them with context or return them as-is; never silently swallow errors, when an error should be ignored, do so explicitly with comment about why it is safe.
- Use `pkg/errors` in this repository for error stack trace and context extension
	- (rarely) Except when using it would cause cyclic dependencies.
- Use `pkg/fsys/fpath` for path manipulation instead of `path/filepath`. but still use `os` for real file operations. Strictly prohibited any string manipulation of paths.
- When focusing on one CLI tool, prevent run compile and testing for unrelated packages, ignore any error for them.
- This project not focus on performance optimization.
	- Prefer multiple simple loops over complex nested loops, deeply recursive, or complex logic in a single block. Even if it wastes some memory.
- Only allow one `type ... struct{}` with methods in a single file. `func`, `interface` and struct without methods does not have this restriction.
- Only allow one `func init()` at package level, and it should be in a dedicated file, typically named `init.go`.
- Private APIs is prefer to be placed inside a `internal` package.
- Prefer using Builder pattern for constructing strings, bytes and other similar data structures. When designing functions that produce such data, prefer output argument for a Builder instance rather than returning a string.
	- Prefer: `func createSomething(bs *strings.Builder, ...) { ... }`
	- Avoid: `func createSomething(...) string { return "" }` or even `func createSomething(...) string { sb := &strings.Builder{}; ...; return sb.String() }`
	- Especially when a function is constructing sequences from multiple other functions or sources. `source1() + source2() + source3()` is strictly discouraged. `source1(sb); source2(sb); source3(sb)` is preferred.
	

## Example Patterns

```go
// 正确: 注释使用中文，错误上下文使用中文，并保留原始错误
if err := doWork(); err != nil {
    return errors.Extend(err, "执行任务失败")
}

// 正确: 错误信息清晰且可定位
return errors.Extend(err, "读取配置文件失败，路径=%s", path)

// 避免: 英文注释和英文错误信息
// load config from file
return errors.Extend(err, "failed to load config")
```

```go
// 避免: 错误信息丢失
if err := doWork(); err != nil { return errors.New("doWork失败") }

// 正确: 返回带有中文上下文的错误
if err := doWork(); err != nil {
    return errors.Extend(err, "执行任务失败")
}
```

```go
// 正确: 现代化语法
for i := range 100 {}
func example(value any) {}

// 避免: 传统语法
for i := 0; i < 100; i++ {}
func example(value interface{}) {}
```
