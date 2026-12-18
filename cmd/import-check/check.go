package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/goforj/godump"
	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/x/errors"
	"github.com/gongt/go/x/lifecycle/app/quit"
	"github.com/gongt/go/x/logger"
	"github.com/gongt/go/x/sourcecode"
	"github.com/gongt/go/x/system/fio"
	"github.com/gongt/go/x/system/fsys"
	fpath "github.com/gongt/go/x/system/path"
)

type CheckCommand struct {
	Recursive bool `long:"recursive" short:"R" description:"是否递归子目录"`
	Inputs    struct {
		Dirs []string
	} `positional-args:"yes" description:"要检查的目录，默认整个项目"`
}

func ExecuteCheck(opts *CheckCommand) {
	dirs := opts.Inputs.Dirs
	if len(dirs) == 0 {
		dirs = append(dirs, ".")
	}
	paths := make([]*fpath.IPath, len(dirs))
	for i, dir := range dirs {
		p := fpath.INew(filepath.Join(".", dir))
		if r, err := p.RealpathExisting(); err != nil {
			panic(err)
		} else {
			paths[i] = r
			logger.Debug("输入", "path", r)
		}
	}

	gomod := myenv.Must1(PrepareModFile(paths[0].Raw()))

	state := &checkState{
		gomod:       gomod,
		rootPath:    paths[0].Raw(),
		packages:    map[string]sourcecode.PackageReader{},
		configFiles: map[string]*configCompiler{},
	}
	for _, path := range paths {
		if opts.Recursive {
			state.collectRecursive(path)
		} else {
			state.collect(path)
		}
	}

	logger.Info(fmt.Sprintf("筛选到 %d 个本地包", len(state.packages)))

	usages := []BlackListUse{}
	for pathRaw, _ := range state.packages {
		p := fpath.INew(pathRaw)
		logger.Debug("检测", "path", p)

		cfgs := state.configsFor(p)
		if len(cfgs) == 0 {
			myenv.NotPossible()
		}

		options := &ListConfig{}

		for idx, cfg := range cfgs {
			if err := cfg.compile(); err != nil {
				panic(err)
			}

			options.List.Allow = append(options.List.Allow, cfg.Allow...)
			if cfg.Allow != nil && options.List.Allow == nil {
				options.List.Allow = make([]string, 0, 0)
			}
			options.List.Deny = append(options.List.Deny, cfg.Deny...)

			if idx == 0 && cfg.Recursive {
				options.Recursive = true
			}
		}

		blkUsages, _ := runBlackList(p, options)
		usages = append(usages, blkUsages...)
	}

	if len(usages) > 0 {
		fmt.Println("以下文件使用了非预期的导入:")
		for _, usage := range usages {
			usage.PrintOutput()
		}
		quit.SetCode(1)
	} else {
		fmt.Println("恭喜，未使用任何黑名单或未在白名单中的包")
		quit.SetCode(0)
	}
}

type checkState struct {
	gomod       sourcecode.GoModFile
	rootPath    string
	packages    map[string]sourcecode.PackageReader
	configFiles map[string]*configCompiler
}

// collect 检测并收集一个目录
func (cs *checkState) collect(path *fpath.IPath) {
	if _, exists := cs.packages[path.Raw()]; exists {
		return
	}

	pkgRead := myenv.Must1(cs.gomod.NewReader(path))
	name, _ := pkgRead.GetPackageName()
	if name == "" {
		logger.Debug("跳过非包目录", "path", path)
		return
	}
	logger.Debug("检测目录", "path", path)

	ok := cs.collectConfigFile(path)
	if !ok {
		logger.Error("找不到关联的配置文件", "path", path)
		return
	}
	cs.packages[path.Raw()] = pkgRead
}

// collectConfigFile 收集树状配置文件
func (cs *checkState) collectConfigFile(path *fpath.IPath) bool {
	from := path.Raw()
	found := false
	for curr := range fsys.ClimbingPath(from) {
		c := curr.Raw()
		if !strings.HasPrefix(c, cs.rootPath) {
			break
		}
		if fnd, exists := cs.configFiles[c]; exists {
			if fnd != nil {
				found = true
			}
			continue
		}

		file := curr.Join("_allow_imports.go")
		if ss, _ := fio.StatExists(file); ss != nil {
			cs.configFiles[c] = &configCompiler{
				file: file,
			}
			found = true
		} else {
			cs.configFiles[c] = nil
		}
	}
	return found
}

func (cs *checkState) collectRecursive(path *fpath.IPath) {
	entries := myenv.Must1(fio.ReadDir(path.Raw()))

	cs.collect(path)

	for _, entry := range entries {
		n := entry.Name()
		if n[0] == '_' || n[0] == '.' {
			continue
		}
		subPath := path.Join(n)
		if entry.Type().IsRegular() {
			continue
		} else if entry.IsDir() {
			cs.collectRecursive(subPath)
		}
	}
}

func (cs *checkState) configsFor(path *fpath.IPath) []*configCompiler {
	ret := []*configCompiler{}
	for curr := range fsys.ClimbingPath(path.Raw()) {
		if c, exists := cs.configFiles[curr.Raw()]; exists && c != nil {
			ret = append(ret, c)
		}
	}
	return ret
}

type configCompiler struct {
	file *fpath.IPath

	Allow     []string
	Deny      []string
	Recursive bool

	compiled bool
}

func (cc *configCompiler) compile() error {
	if cc.compiled {
		return nil
	}
	cc.compiled = true

	r, err := sourcecode.ParseSingleSyntax(cc.file)
	if err != nil {
		logger.Error("解析配置文件失败", "file", cc.file, "error", err)
		return errors.NewAnonymous("解析配置文件失败").WithDetails("file", cc.file, "error", err)
	}

	for _, decl := range r.AST.Decls {
		switch decl := decl.(type) {
		case *ast.GenDecl:
			if decl.Tok != token.VAR {
				return errors.NewAnonymous("不支持的声明类型").WithDetails("file", cc.file, "decl", godump.DumpStr(decl))
			}
			for _, spec_any := range decl.Specs {
				spec := spec_any.(*ast.ValueSpec)
				if len(spec.Names) != 1 {
					return errors.NewAnonymous("每次只能声明一个变量").WithDetails("file", cc.file, "spec", godump.DumpStr(spec))
				}
				if len(spec.Values) != 1 {
					return errors.NewAnonymous("声明必须有一个值").WithDetails("file", cc.file, "spec", godump.DumpStr(spec))
				}

				name := spec.Names[0].Name
				value_any := spec.Values[0]

				// logger.Info("解析变量", "name", name)
				switch strings.ToLower(name) {
				case "allow":
					if arr, err := cc.stringArray(&value_any); err != nil {
						return err
					} else {
						if cc.Allow == nil {
							cc.Allow = make([]string, 0, 10)
						}
						cc.Allow = append(cc.Allow, arr...)
					}
				case "deny":
					if arr, err := cc.stringArray(&value_any); err != nil {
						return err
					} else {
						if cc.Deny == nil {
							cc.Deny = make([]string, 0, 10)
						}
						cc.Deny = append(cc.Deny, arr...)
					}
				case "recursive":
					if ident, ok := value_any.(*ast.Ident); ok {
						cc.Recursive = fmt.Sprintf("%v", ident) == "true"
					} else {
						return errors.NewAnonymous("Recursive 不是标识符").WithDetails("value", godump.DumpStr(value_any))
					}
				default:
					return errors.NewAnonymous("不支持的变量名").WithDetails("file", cc.file, "name", spec.Names[0].Name)
				}
			}
		default:
			return errors.NewAnonymous("不支持的声明类型").WithDetails("file", cc.file, "decl", godump.DumpStr(decl))
		}
	}
	return nil
}

func (cc *configCompiler) stringArray(value *ast.Expr) ([]string, error) {
	ret := []string{}
	if compLit, ok := (*value).(*ast.CompositeLit); ok {
		for _, elt := range compLit.Elts {
			if basicLit, ok := elt.(*ast.BasicLit); ok && basicLit.Kind == token.STRING {
				unquoted, err := strconv.Unquote(basicLit.Value)
				if err != nil {
					return nil, errors.Extend(err, "无法解析字符串 %s", basicLit.Value)
				}
				ret = append(ret, unquoted)
			} else {
				return nil, errors.NewAnonymous("数组内不是字符串").WithDetails("value", godump.DumpStr(elt))
			}
		}
		return ret, nil
	} else {
		return nil, errors.NewAnonymous("值不是字符串数组").WithDetails("value", godump.DumpStr(value))
	}
}
