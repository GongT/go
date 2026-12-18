// Package main 生成 os 文件操作的 FIO 包装代码。
package main

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/internal/types/iterator"
	"github.com/gongt/go/tools/codegen"
	"github.com/gongt/go/x/errors"
	"github.com/gongt/go/x/lifecycle/app/quit"
	"github.com/gongt/go/x/sourcecode"
	fpath "github.com/gongt/go/x/system/path"
)

// MAGIC_STRING 用于确认生成文件归属于当前生成器。
const MAGIC_STRING = "0203db2f-7242-4036-aef6-f3c60b9b6a28"

// Options 保存生成器的命令行选项。
type Options struct {
}

// main 解析生成器参数并写入生成后的 FIO 包装文件。
func main() {
	defer quit.Finalize()

	env := myenv.Must1(codegen.CreateEnvironment("github.com/gongt/go/x/system/fio/internal", MAGIC_STRING))

	var opts Options
	myenv.Must(env.ParseArgs(&opts))
	myenv.Must(env.NoMoreArgs())

	bs := sourcecode.NewGoFileBuffer()
	writer := myenv.Must1(env.NewOutput(env.InputPath(), bs))
	codegen.WriteGeneratorComment(bs.Heading(), env.GeneratorName(), nil)
	myenv.Must(generate(bs))
	myenv.Must(writer.WriteFile())

	quit.SetCode(0)
}

// generate 读取 os 包并生成适用于 FIO 的函数包装。
func generate(bs sourcecode.GoFileBuffer) errors.Error {
	goroot := runtime.GOROOT() // 此为生成器，不需要考虑用户环境的 GOROOT
	reader, err := sourcecode.NewPackageReader(fpath.INew(goroot).Join("src", "os"))
	if err != nil {
		return errors.Extend(err, "创建 os 包读取器失败")
	}
	// 只读取 os 包自身的声明，不遍历其子包。
	reader.Recursive = false
	files, err := reader.LoadFiles(0)
	if err != nil {
		return errors.Extend(err, "读取 os 包失败")
	}

	// 先筛选可见函数，再按名称排序，使输出结果保持稳定。
	type function struct {
		decl *ast.FuncDecl
		file sourcecode.FileInfo
	}
	var functions []function
	for path, file := range iterator.SortedMap(files) {
		if file.Container().Path() != "os" {
			continue
		}
		fname := filepath.Base(path)
		if isBlackListFile(fname) {
			fmt.Fprintf(bs, "// blacklist: %s\n", fname)
			continue
		}

		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !fn.Name.IsExported() {
				continue
			}
			functions = append(functions, function{fn, file})
		}
	}
	if len(functions) == 0 {
		return errors.NewAnonymous("未找到 os 包函数")
	}

	fmt.Fprintf(bs, "\n\n")

	slices.SortFunc(functions, func(a, b function) int { return strings.Compare(a.decl.Name.Name, b.decl.Name.Name) })

	skipped := []string{}
	for _, fn := range functions {
		if added, err := emitFunction(bs, fn.decl, fn.file); err != nil {
			return errors.Extend(err, "生成 os.%s 包装失败", fn.decl.Name.Name)
		} else if !added {
			skipped = append(skipped, fn.decl.Name.Name)
		}
	}

	if len(skipped) > 0 {
		fmt.Fprintln(bs, "\n/* 以下函数被跳过 */")

		osPkg := bs.AddImport("os")
		for _, name := range skipped {
			fmt.Fprintf(bs, "// [%s.%s]\n", osPkg, name)
		}
	}

	return nil
}

// isPathParameter 判断参数是否应转换为 fpath.PathLike。
func isPathParameter(function, name string, typ ast.Expr) bool {
	id, ok := typ.(*ast.Ident)
	// NewFile 的 name 描述文件名而非需要转换的路径参数。
	if function == "NewFile" || !ok || id.Name != "string" {
		return false
	}
	switch name {
	case "name", "dir", "path", "oldname", "newname", "oldpath", "newpath":
		return true
	default:
		return false
	}
}

// parameter 保存函数参数或返回值的名称与语法类型。
type parameter struct {
	name string
	typ  ast.Expr
}

// parameters 将 AST 字段列表展开为逐项参数，保留未命名字段。
func parameters(fields *ast.FieldList) []parameter {
	if fields == nil {
		return nil
	}
	var result []parameter
	for _, field := range fields.List {
		if len(field.Names) == 0 {
			result = append(result, parameter{typ: field.Type})
		} else {
			for _, name := range field.Names {
				result = append(result, parameter{name: name.Name, typ: field.Type})
			}
		}
	}
	return result
}

// renderType 将 os 源码中的类型表达式转换为生成文件可用的类型名称。
func renderType(bs sourcecode.GoFileBuffer, file sourcecode.FileInfo, expr ast.Expr) (string, errors.Error) {
	switch typ := expr.(type) {
	case *ast.Ident:
		if types.Universe.Lookup(typ.Name) != nil {
			return typ.Name, nil
		}
		return bs.QualifyTypeName("os", typ.Name), nil
	case *ast.StarExpr:
		elem, err := renderType(bs, file, typ.X)
		return "*" + elem, err
	case *ast.ArrayType:
		elem, err := renderType(bs, file, typ.Elt)
		if err != nil {
			return "", err
		}
		var length strings.Builder
		if typ.Len != nil {
			if err := format.Node(&length, token.NewFileSet(), typ.Len); err != nil {
				return "", errors.Extend(err, "解析数组长度失败")
			}
		}
		return "[" + length.String() + "]" + elem, nil
	case *ast.Ellipsis:
		elem, err := renderType(bs, file, typ.Elt)
		return "..." + elem, err
	case *ast.SelectorExpr:
		pkg, ok := typ.X.(*ast.Ident)
		if !ok {
			return "", errors.NewAnonymous("无法解析类型所属的包")
		}
		// 通过源文件的导入别名定位限定类型的真实包路径。
		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return "", errors.Extend(err, "解析导入路径失败")
			}
			alias := path[strings.LastIndex(path, "/")+1:]
			if spec.Name != nil {
				alias = spec.Name.Name
			}
			if alias == pkg.Name {
				return bs.QualifyTypeName(path, typ.Sel.Name), nil
			}
		}
		return "", errors.NewAnonymous("找不到类型所属的包: %s", pkg.Name)
	default:
		return "", errors.NewAnonymous("不支持的函数签名类型: %T", expr)
	}
}

// emitFunction 为符合包装条件的 os 函数写入 FIO 包装代码。
func emitFunction(bs sourcecode.GoFileBuffer, fn *ast.FuncDecl, file sourcecode.FileInfo) (bool, errors.Error) {
	name := fn.Name.Name
	if isBlackListFunc(name) {
		return false, nil
	}

	inputs, outputs := parameters(fn.Type.Params), parameters(fn.Type.Results)
	var paths, errorResults []int
	var hasStringReturn bool
	// 识别路径参数及需要包装的错误返回值，决定该函数是否纳入生成结果。
	for i, param := range inputs {
		if isPathParameter(name, param.name, param.typ) {
			paths = append(paths, i)
		}
	}
	for i, result := range outputs {
		if id, ok := result.typ.(*ast.Ident); ok {
			switch id.Name {
			case "error":
				errorResults = append(errorResults, i)
			case "string":
				hasStringReturn = true
			}
		}
	}
	if len(paths) == 0 && len(errorResults) == 0 && !hasStringReturn {
		return false, nil
	}

	osPkg := bs.AddImport("os")
	var typeParams, params, args, results, resultNames, returnValues []string
	// 路径参数使用 PathLike 泛型接收，并在调用 os 函数前转换成字符串。
	for i, param := range inputs {
		arg := fmt.Sprintf("arg%d", i+1)
		typ, err := renderType(bs, file, param.typ)
		if err != nil {
			return false, err
		}
		if index := slices.Index(paths, i); index >= 0 {
			typeParam := fmt.Sprintf("T%d", index+1)
			fpathPkg := bs.AddImport("github.com/gongt/go/x/system/path")
			typeParams = append(typeParams, typeParam+" "+fpathPkg+".PathLike")
			typ = typeParam
			arg = fmt.Sprintf("%s.ToString(arg%d)", fpathPkg, i+1)
		} else if _, ok := param.typ.(*ast.Ellipsis); ok {
			arg += "..."
		}
		params = append(params, fmt.Sprintf("arg%d %s", i+1, typ))
		args = append(args, arg)
	}
	for i, result := range outputs {
		typ, err := renderType(bs, file, result.typ)
		if err != nil {
			return false, err
		}
		if id, ok := result.typ.(*ast.Ident); ok && id.Name == "error" {
			typ = bs.QualifyTypeName("github.com/gongt/go/x/errors", "Error")
		}
		resultName := fmt.Sprintf("result%d", i+1)
		returnValue := resultName
		if id, ok := result.typ.(*ast.Ident); ok && id.Name == "string" {
			fpathPkg := bs.AddImport("github.com/gongt/go/x/system/path")
			typ = fpathPkg + ".Path"
			returnValue = fmt.Sprintf("%s.Make(%s)", fpathPkg, resultName)
		}
		results = append(results, typ)
		resultNames = append(resultNames, resultName)
		returnValues = append(returnValues, returnValue)
	}

	fmt.Fprintf(bs, "// %s @see [%s.%s]\nfunc %s", name, osPkg, name, name)
	if len(typeParams) > 0 {
		fmt.Fprintf(bs, "[%s]", strings.Join(typeParams, ", "))
	}
	fmt.Fprintf(bs, "(%s)", strings.Join(params, ", "))
	if len(results) > 0 {
		fmt.Fprintf(bs, " (%s)", strings.Join(results, ", "))
	}
	fmt.Fprintln(bs, " {")
	if len(resultNames) > 0 {
		fmt.Fprintf(bs, "%s := ", strings.Join(resultNames, ", "))
	}
	fmt.Fprintf(bs, "%s.%s(%s)\n", osPkg, name, strings.Join(args, ", "))
	if len(errorResults) > 0 {
		path := `""`
		if len(paths) > 0 {
			path = fmt.Sprintf("arg%d", paths[0]+1)
		}
		fsys := bs.AddImport("github.com/gongt/go/x/system/fsys")
		// 将 os 返回的普通错误替换为带文件路径信息的文件系统错误。
		for _, i := range errorResults {
			result := resultNames[i]
			wrappedResult := fmt.Sprintf("wrapped%d", i+1)
			fmt.Fprintf(bs, "%s := %s.WrapFileSystemError(%s, %s)\n", wrappedResult, fsys, result, path)
			returnValues[i] = wrappedResult
		}
	}
	if len(resultNames) > 0 {
		fmt.Fprintf(bs, "return %s\n", strings.Join(returnValues, ", "))
	}
	fmt.Fprintln(bs, "}")
	return true, nil
}

// isBlackListFunc 判断函数是否不应被包装。
func isBlackListFunc(name string) bool {
	blackList := []string{}
	return slices.Contains(blackList, name)
}

// isBlackListFile 判断 os 源文件是否应排除在生成范围之外。
func isBlackListFile(name string) bool {
	blackList := []string{
		"exec.go",
		"proc.go",
		"sys.go",
		"env.go",
	}
	return slices.Contains(blackList, name)
}
