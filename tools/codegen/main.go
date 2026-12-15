package codegen

import (
	"os"
	"testing"
	"unsafe"

	"github.com/gongt/go/internal/errors"
	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/tools/codegen/internal"
	"github.com/gongt/go/x/ifaces"
	"github.com/gongt/go/x/logger"
	"github.com/gongt/go/x/sourcecode"
	"github.com/gongt/go/x/system/fpath"
	"github.com/gongt/go/x/system/fsys"
	"github.com/jessevdk/go-flags"
)

type codegenOptions struct {
	InputFile string `long:"input" description:"生成模板文件路径" env:"GOFILE" required:"true"`
}

type GeneratorEnvironment = *generatorEnvironment
type generatorEnvironment struct {
	InputFile    *fpath.IPath
	contentCache []byte

	Cwd           *fpath.IPath // 启动时的工作目录
	workspaceRoot *fpath.IPath // 工作区根目录，go.mod所在目录

	unusedArgs []string // 从未使用的命令行参数

	GeneratorFullName string // 工具执行方式，例如 "github.com/gongt/go/cmd/exports"
	magicBytes        []byte // GUID
	goMod             sourcecode.GoModFile
	inputReader       sourcecode.PackageReader
}

var CurrentGenerator GeneratorEnvironment

func GetEnvironment() GeneratorEnvironment {
	if CurrentGenerator == nil {
		panic(errors.NewAnonymous("当前没有生成器环境"))
	}
	return CurrentGenerator
}

func TestingEnvironment(t *testing.T) GeneratorEnvironment {
	cwd := fpath.INew(myenv.Must1(os.Getwd()))
	ret := &generatorEnvironment{
		GeneratorFullName: "testing",
		magicBytes:        []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16},
		Cwd:               cwd,
		contentCache:      []byte{},
	}

	var err error

	ret.goMod, err = sourcecode.FindGoMod(cwd)
	if err != nil {
		panic(errors.Extend(err, "无法找到go.mod文件"))
	}
	ret.workspaceRoot = ret.goMod.Dir()

	return ret
}

func CreateEnvironment(myName string, magic string) (GeneratorEnvironment, error) {
	var ret = &generatorEnvironment{
		GeneratorFullName: myName,
		magicBytes:        unsafe.Slice(unsafe.StringData(magic), len(magic)),
	}

	cwd, err := os.Getwd()
	if err != nil {
		return nil, errors.Extend(err, "无法获取当前工作目录")
	}
	ret.Cwd = fpath.INew(cwd)

	CurrentGenerator = ret
	return CurrentGenerator, nil
}

func (env GeneratorEnvironment) GeneratorName() string       { env.assert(); return env.GeneratorFullName }
func (env GeneratorEnvironment) InputPath() *fpath.IPath     { env.assert(); return env.InputFile }
func (env GeneratorEnvironment) InputPathRaw() string        { env.assert(); return env.InputFile.Raw() }
func (env GeneratorEnvironment) InputContent() []byte        { env.assert(); return env.contentCache }
func (env GeneratorEnvironment) Magic() []byte               { env.assert(); return env.magicBytes }
func (env GeneratorEnvironment) WorkspaceRoot() *fpath.IPath { env.assert(); return env.workspaceRoot }
func (env GeneratorEnvironment) UnusedArgs() []string        { env.assert(); return env.unusedArgs }

func (env GeneratorEnvironment) NoMoreArgs() error {
	env.assert()
	un := env.UnusedArgs()
	if len(un) > 0 {
		panic(errors.NewAnonymous("未知命令行参数: %s", un[0]).WithDetails("args", un))
	}
	return nil
}

func (env GeneratorEnvironment) assert() {
	myenv.AssertPtr("InputFile", env.InputFile)
}

func (env GeneratorEnvironment) ParseArgs[T any](configs T) error {
	opts := struct {
		codegenOptions
		Parent T
	}{
		Parent: configs,
	}

	parser := flags.NewParser(&opts, flags.Default)
	logger.ApplyParser(parser)
	unused, err := parser.Parse()
	if err != nil {
		if e, ok := errors.AsType[*flags.Error](err); ok {
			if e.Type == flags.ErrHelp {
				os.Exit(0)
			} else {
				os.Exit(1)
			}
		}
		return errors.Extend(err, "无法解析命令行参数")
	}
	env.unusedArgs = unused

	if opts.InputFile == "" {
		return errors.NewAnonymous("未发现GOFILE环境，必须通过--input提供输入文件路径")
	}

	return env.doneParseArgs(opts.InputFile)
}

func (env GeneratorEnvironment) ParseArgsFixedInput(inputFile string, configs any) error {
	parser := flags.NewParser(configs, flags.Default)
	logger.ApplyParser(parser)
	unused, err := parser.Parse()
	if err != nil {
		if e, ok := errors.AsType[*flags.Error](err); ok {
			if e.Type == flags.ErrHelp {
				os.Exit(0)
			} else {
				os.Exit(1)
			}
		}
		return errors.Extend(err, "无法解析命令行参数")
	}
	env.unusedArgs = unused

	return env.doneParseArgs(inputFile)
}

func (env GeneratorEnvironment) doneParseArgs(inputFile string) error {
	inFile := env.Cwd.Resolve(inputFile)
	inFile, err := inFile.RealpathMissing()
	if err != nil {
		return err
	}
	env.InputFile = inFile

	env.goMod, err = sourcecode.FindGoMod(env.InputFile)
	if err != nil {
		return errors.Extend(err, "无法找到go.mod文件")
	}
	env.workspaceRoot = env.goMod.Dir()

	data, err := fsys.ReadFileOrEmpty(env.InputFile)
	if err != nil {
		return errors.Extend(err, "无法读取输入文件").WithDetails("path", env.InputFile)
	}
	env.contentCache = data

	return nil
}

func (env *generatorEnvironment) NewGoOutput[T fpath.PathLike](ipath T) (r *internal.SafeTextWriter, goBuffer sourcecode.GoFileBuffer, err error) {
	env.assert()
	goBuffer = sourcecode.NewGoFileBuffer()
	r, err = env.NewOutput(ipath, goBuffer)
	return
}

func (env *generatorEnvironment) NewOutput[T fpath.PathLike](ipath T, content ifaces.ToBytes) (*internal.SafeTextWriter, error) {
	env.assert()
	var errs []error
	path := fpath.ToImmutable(ipath)

	if path.IsAbs() {
		if !fpath.IsLocal(path, env.workspaceRoot) {
			return nil, errors.NewAnonymous("拒绝向项目外输出文件").WithDetails("path", path, "projectDir", env.workspaceRoot)
		}
	} else {
		path = env.Cwd.Join(path)
	}

	r := internal.NewTextWriter(path, env.magicBytes, content)

	if buffer, ok := content.(sourcecode.GoFileBuffer); ok {
		buffer.Heading().WriteString(env.DoNotModify())

		md := env.GoMod()
		if import_path, err := md.CalculateImportPath(path); err != nil {
			errs = append(errs, err)
		} else {
			buffer.SetPackagePath(import_path)
		}

		if rdr, err := env.CreateAstReader(path.Dir()); err != nil {
			errs = append(errs, err)
		} else {
			rdr.IgnoreFile = func(fullPath fpath.IPath) bool {
				return fullPath.Base().Name == path.Base().Name
			}

			if name, err := rdr.DetectPackageName(); err != nil {
				errs = append(errs, err)
			} else {
				buffer.SetPackageName(name)
			}
		}
	}

	if err := r.Prepare(); err != nil {
		return nil, errors.Extend(err, "无法准备输出文件").WithDetails("path", r.Path())
	}

	return r, errors.Join(errs...)
}

func (env GeneratorEnvironment) CreateAstReader[T fpath.PathLike](dirPath T) (sourcecode.PackageReader, error) {
	env.assert()
	iDir := fpath.ToImmutable(dirPath)
	is_input_dir := fpath.IsEquals(iDir, env.InputFile.Dir())

	if is_input_dir && env.inputReader != nil {
		return env.inputReader, nil
	}

	rdr, err := sourcecode.NewPackageReader(iDir)
	if rdr != nil {
		sourcecode.ReuseGoMod(rdr, env.GoMod())
		if is_input_dir {
			env.inputReader = rdr
		}
	}
	return rdr, err
}

func (env GeneratorEnvironment) DoNotModify() string {
	env.assert()
	return internal.CreateSafeGuardComment(env.magicBytes, env.GeneratorFullName)
}

func (env GeneratorEnvironment) GoMod() sourcecode.GoModFile {
	env.assert()
	if env.goMod != nil {
		return env.goMod
	}
	modFile := sourcecode.OpenGoMod(env.workspaceRoot.Join("go.mod"))
	env.goMod = modFile
	return modFile
}
