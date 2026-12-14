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
	"github.com/gongt/go/pkg/signals"
	"github.com/gongt/go/tools/codegen"
	"github.com/gongt/go/x/errors"
	"github.com/gongt/go/x/sourcecode"
	"github.com/gongt/go/x/system/fpath"
)

const MAGIC_STRING = "0203db2f-7242-4036-aef6-f3c60b9b6a28"

type Options struct {
}

func main() {
	defer signals.AppQuit.Finalize()

	env := myenv.Must1(codegen.CreateEnvironment("github.com/gongt/go/x/system/fio/internal/create", MAGIC_STRING))

	var opts Options
	myenv.Must(env.ParseArgs(&opts))
	myenv.Must(env.NoMoreArgs())

	bs := sourcecode.NewGoFileBuffer()
	writer := myenv.Must1(env.NewOutput(env.InputPath(), bs))
	codegen.WriteGeneratorComment(bs.Heading(), env.GeneratorName(), nil)
	myenv.Must(generate(bs))
	myenv.Must(writer.WriteFile())

	signals.AppQuit.Set(0)
}

func generate(bs sourcecode.GoFileBuffer) error {
	reader, err := sourcecode.NewPackageReader(fpath.INew(runtime.GOROOT()).Join("src", "os"))
	if err != nil {
		return errors.Extend(err, "创建 os 包读取器失败")
	}
	reader.Recursive = false
	files, err := reader.ReadFilesAst("")
	if err != nil {
		return errors.Extend(err, "读取 os 包失败")
	}

	type function struct {
		decl *ast.FuncDecl
		file sourcecode.FileInfo
	}
	var functions []function
	for path, file := range files {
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

func isPathParameter(function, name string, typ ast.Expr) bool {
	id, ok := typ.(*ast.Ident)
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

type parameter struct {
	name string
	typ  ast.Expr
}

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

func renderType(bs sourcecode.GoFileBuffer, file sourcecode.FileInfo, expr ast.Expr) (string, error) {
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

func emitFunction(bs sourcecode.GoFileBuffer, fn *ast.FuncDecl, file sourcecode.FileInfo) (bool, error) {
	name := fn.Name.Name
	if isBlackListFunc(name) {
		return false, nil
	}

	inputs, outputs := parameters(fn.Type.Params), parameters(fn.Type.Results)
	var paths, errorResults []int
	var hasStringReturn bool
	for i, param := range inputs {
		if isPathParameter(name, param.name, param.typ) {
			paths = append(paths, i)
		}
	}
	for i, result := range outputs {
		if id, ok := result.typ.(*ast.Ident); ok {
			if id.Name == "error" {
				errorResults = append(errorResults, i)
			} else if id.Name == "string" {
				hasStringReturn = true
			}
		}
	}
	if len(paths) == 0 && len(errorResults) == 0 && !hasStringReturn {
		return false, nil
	}

	osPkg := bs.AddImport("os")
	var typeParams, params, args, results, resultNames, returnValues []string
	for i, param := range inputs {
		arg := fmt.Sprintf("arg%d", i+1)
		typ, err := renderType(bs, file, param.typ)
		if err != nil {
			return false, err
		}
		if index := slices.Index(paths, i); index >= 0 {
			typeParam := fmt.Sprintf("T%d", index+1)
			fpathPkg := bs.AddImport("github.com/gongt/go/x/system/fpath")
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
		resultName := fmt.Sprintf("result%d", i+1)
		returnValue := resultName
		if id, ok := result.typ.(*ast.Ident); ok && id.Name == "string" {
			fpathPkg := bs.AddImport("github.com/gongt/go/x/system/fpath")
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
		for _, i := range errorResults {
			result := resultNames[i]
			fmt.Fprintf(bs, "%s = %s.WrapFileSystemError(%s, %s)\n", result, fsys, result, path)
		}
	}
	if len(resultNames) > 0 {
		fmt.Fprintf(bs, "return %s\n", strings.Join(returnValues, ", "))
	}
	fmt.Fprintln(bs, "}")
	return true, nil
}

func isBlackListFunc(name string) bool {
	blackList := []string{}
	return slices.Contains(blackList, name)
}

func isBlackListFile(name string) bool {
	blackList := []string{
		"exec.go",
		"proc.go",
		"sys.go",
		"env.go",
	}
	return slices.Contains(blackList, name)
}
