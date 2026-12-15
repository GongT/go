package core

import (
	"bytes"
	"compress/gzip"
	"context"
	stderrors "errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gongt/go/internal/errors"
	"github.com/gongt/go/internal/myenv"
	consolehandler "github.com/gongt/go/x/logger/internal/console"
	filehandler "github.com/gongt/go/x/logger/internal/file"
	"github.com/gongt/go/x/logger/internal/shared"
	"github.com/gongt/go/x/system/fpath"
	"github.com/gongt/go/x/system/fsys"
)

// trackedFile 保存运行时负责关闭的日志文件及其路径。
type trackedFile struct {
	file       *os.File
	path       string
	compressed bool
}

// runtimeState 管理本次启动的文件、动态级别、控制台协调器和关闭状态。
type runtimeState struct {
	mu      sync.RWMutex
	closeMu sync.Mutex

	config config

	// 日志运行目录，带有时间戳
	runDir string

	mainFile *trackedFile
	files    map[*trackedFile]struct{}

	console        *consoleController
	consoleEnabled atomic.Bool

	consoleVar slog.LevelVar
	fileVar    slog.LevelVar

	closed   bool
	closing  bool
	closeErr error
}

// lockedFileWriter 在运行时锁保护下向日志文件写入数据。
type lockedFileWriter struct {
	runtime      *runtimeState
	file         *trackedFile
	allowClosing bool
}

func (w lockedFileWriter) Write(data []byte) (int, error) {
	w.runtime.mu.RLock()
	defer w.runtime.mu.RUnlock()
	if w.runtime.closed || w.runtime.closing && !w.allowClosing {
		return 0, ErrClosed
	}
	if !w.file.compressed {
		return w.file.file.Write(data)
	}
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(data); err != nil {
		return 0, errors.Extend(err, "压缩日志失败，路径=%s", w.file.path)
	}
	if err := writer.Close(); err != nil {
		return 0, errors.Extend(err, "完成日志压缩失败，路径=%s", w.file.path)
	}
	n, err := w.file.file.Write(compressed.Bytes())
	if err != nil {
		return 0, errors.Extend(err, "写入压缩日志失败，路径=%s", w.file.path)
	}
	if n != compressed.Len() {
		return 0, errors.Extend(io.ErrShortWrite, "写入压缩日志不完整，路径=%s", w.file.path)
	}
	return len(data), nil
}

func newRuntime(cfg config) (*runtimeState, error) {
	if cfg.retention < 0 {
		return nil, errors.NewAnonymous("日志保留数量不能小于0")
	}
	if err := loadEnvironmentTags(); err != nil {
		return nil, err
	}

	var runDir, filename string
	if value, ok := os.LookupEnv("LOGGER_RUN_DIR"); ok && value != "" {
		runDir = value
		var err error
		filename, err = storeFilename(cfg.store)
		if err != nil {
			return nil, err
		}
		if cfg.store == "" {
			filename = trySeqFilename(runDir, filename)
		}
	} else {
		if root, name, err := resolveStore(cfg.store); err != nil {
			return nil, err
		} else {
			if err := os.MkdirAll(root, 0o755); err != nil {
				return nil, errors.Extend(err, "创建日志根目录失败，路径=%s", root)
			}
			timestamp := time.Now().Format(time.DateTime)
			currentDir := fpath.New(root).Join(timestamp).Raw()
			if err := os.MkdirAll(currentDir, 0o755); err != nil {
				if os.IsExist(err) {
					return nil, errors.Extend(err, "日志运行目录时间戳冲突，路径=%s", currentDir)
				}
				return nil, errors.Extend(err, "创建日志运行目录失败，路径=%s", currentDir)
			}
			latest := fpath.New(root).Join("latest")
			if err := fsys.EnsureLinkTarget(latest, timestamp); err != nil {
				return nil, errors.Extend(err, "更新最新日志目录链接失败，路径=%s", latest.Raw())
			}

			runDir = currentDir
			filename = name
		}
	}

	rt := &runtimeState{
		config:  cfg,
		runDir:  runDir,
		files:   make(map[*trackedFile]struct{}),
		console: controller,
	}
	rt.consoleVar.Set(cfg.consoleLevel)
	rt.fileVar.Set(cfg.fileLevel)
	rt.consoleEnabled.Store(cfg.consoleEnable)
	mainPath := filepath.Join(runDir, filename)
	mainFile, err := rt.openFile(mainPath)
	if err != nil {
		return nil, err
	}
	rt.mainFile = mainFile

	// go func() {
	// 	err := pruneRunDirectories(runRoot, cfg.retention, filepath.Base(runDir))
	// 	if err != nil {
	// 		rt.
	// 	}
	// }()

	return rt, nil
}

func publishRunDir(rt *runtimeState) error {
	if err := os.Setenv("LOGGER_RUN_DIR", rt.runDir); err != nil {
		return errors.Extend(err, "设置日志运行目录环境变量失败，路径=%s", rt.runDir)
	}
	return nil
}

func resolveStore(store string) (string, string, error) {
	filename, err := storeFilename(store)
	if err != nil {
		return "", "", err
	}
	if store == "" {
		root, err := defaultLogRoot()
		if err != nil {
			return "", "", err
		}
		return root, filename, nil
	}
	if filepath.IsAbs(store) {
		clean := filepath.Clean(store)
		if storeIsDirectory(store) {
			return clean, filename, nil
		}
		return filepath.Dir(clean), filename, nil
	}
	root, err := defaultLogRoot()
	if err != nil {
		return "", "", err
	}
	if storeIsDirectory(store) {
		if !filepath.IsLocal(store) {
			return "", "", errors.NewAnonymous("日志目录必须位于默认日志根目录内")
		}
		return filepath.Join(root, filepath.Clean(store)), filename, nil
	}
	return root, filename, nil
}

func storeFilename(store string) (string, error) {
	if store == "" {
		return "main.jsonl", nil
	}
	clean := filepath.Clean(store)
	if filepath.IsAbs(store) && clean == string(filepath.Separator) {
		return "", errors.NewAnonymous("主日志路径不能是文件系统根目录")
	}
	if storeIsDirectory(store) {
		if !filepath.IsAbs(store) && !filepath.IsLocal(store) {
			return "", errors.NewAnonymous("日志目录必须位于默认日志根目录内")
		}
		return "main.jsonl", nil
	}
	if filepath.IsAbs(store) {
		return filepath.Base(clean), nil
	}
	if filepath.Base(store) != store || store == "." || store == ".." {
		return "", errors.NewAnonymous("主日志相对路径只能是单个文件名")
	}
	return store, nil
}

func storeIsDirectory(store string) bool {
	if store == "" {
		return false
	}
	if os.IsPathSeparator(store[len(store)-1]) {
		return true
	}
	return filepath.Ext(filepath.Base(filepath.Clean(store))) == ""
}

func trySeqFilename(runDir, filename string) string {
	base := filename
	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(base, ext)
	for i := 1; i < 100; i++ {
		path := filepath.Join(runDir, base)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return base
		}
		base = fmt.Sprintf("%s-%d%s", name, i, ext)
	}
	panic("无法生成唯一的日志文件名")
}

func defaultLogRoot() (string, error) {
	if myenv.IsLinux {
		if value, ok := os.LookupEnv("LOGS_DIRECTORY"); ok && value != "" {
			first := strings.SplitN(value, ":", 2)[0]
			if !filepath.IsAbs(first) {
				return "", errors.NewAnonymous("LOGS_DIRECTORY首个路径必须是绝对路径：%s", first)
			}
			return filepath.Clean(first), nil
		}
	}
	executable, err := os.Executable()
	if err != nil {
		return "", errors.Extend(err, "获取可执行文件路径失败")
	}
	return filepath.Join(filepath.Dir(executable), "logs"), nil
}

func (rt *runtimeState) openFile(path string) (*trackedFile, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, errors.Extend(err, "创建日志文件目录失败，路径=%s", filepath.Dir(path))
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, errors.Extend(err, "打开日志文件失败，路径=%s", path)
	}
	tracked := &trackedFile{
		file:       file,
		path:       path,
		compressed: fpath.New(path).Base().Ext() == ".gz",
	}
	rt.mu.Lock()
	if rt.closed || rt.closing {
		rt.mu.Unlock()
		if closeErr := file.Close(); closeErr != nil {
			return nil, errors.Extend(closeErr, "关闭未登记的日志文件失败，路径=%s", path)
		}
		return nil, ErrClosed
	}
	rt.files[tracked] = struct{}{}
	rt.mu.Unlock()
	return tracked, nil
}

func (rt *runtimeState) openChild(store string) (*trackedFile, error) {
	if store == "" {
		return nil, errors.NewAnonymous("子日志文件路径不能为空")
	}
	if !filepath.IsLocal(store) || strings.HasSuffix(store, string(filepath.Separator)) {
		return nil, errors.NewAnonymous("子日志路径不能是绝对路径或包含路径遍历")
	}
	clean := filepath.Clean(store)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return nil, errors.NewAnonymous("子日志路径不能为空或越界")
	}
	path := filepath.Join(rt.runDir, clean)
	relative, err := filepath.Rel(rt.runDir, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return nil, errors.NewAnonymous("子日志路径不能越出运行目录")
	}
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		if err = os.Remove(path); err != nil {
			return nil, errors.Extend(err, "删除符号链接失败，路径=%s", path)
		}
	} else if err != nil && !os.IsNotExist(err) {
		return nil, errors.Extend(err, "检查子日志文件失败，路径=%s", path)
	}
	return rt.openFile(path)
}

func pruneRunDirectories(root string, retention int, current string) error {
	if retention < 0 {
		return errors.NewAnonymous("日志保留数量不能小于0")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return errors.Extend(err, "读取日志根目录失败，路径=%s", root)
	}
	// runDirectory 保存一个受管理运行目录及其时间戳。
	type runDirectory struct {
		name string
		time time.Time
	}
	var directories []runDirectory
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		parsed, err := time.ParseInLocation(time.DateTime, entry.Name(), time.Local)
		if err != nil || parsed.Format(time.DateTime) != entry.Name() {
			continue
		}
		directories = append(directories, runDirectory{name: entry.Name(), time: parsed})
	}
	sort.Slice(directories, func(i, j int) bool {
		return directories[i].time.Before(directories[j].time)
	})
	oldDirectories := make([]runDirectory, 0, len(directories))
	for _, directory := range directories {
		if directory.name != current {
			oldDirectories = append(oldDirectories, directory)
		}
	}
	excess := len(oldDirectories) - retention
	for _, directory := range oldDirectories[:max(excess, 0)] {
		path := filepath.Join(root, directory.name)
		if err := os.RemoveAll(path); err != nil {
			return errors.Extend(err, "清理过期日志目录失败，路径=%s", path)
		}
	}
	return nil
}

func (rt *runtimeState) newHandler(node *loggerNode, file *trackedFile, consoleEnabled *atomic.Bool) slog.Handler {
	state := shared.State{
		Tag: node.tag,
		Level: func(console bool) slog.Level {
			level, _ := node.level(console)
			return level
		},
		TagEnabled:     func() bool { return tagEnabledFor(node) },
		ConsoleEnabled: consoleEnabled.Load,
		Check: func() error {
			if rt.isClosingOrClosed() {
				return ErrClosed
			}
			return nil
		},
	}
	fileHandler := filehandler.New(state, lockedFileWriter{runtime: rt, file: file})
	consoleHandler := consolehandler.New(state, func(data []byte) error {
		return rt.console.write(node, data)
	})
	return slog.NewMultiHandler(fileHandler, consoleHandler)
}

func (rt *runtimeState) configSnapshot() config {
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	cfg := rt.config
	cfg.consoleLevel = rt.consoleVar.Level()
	cfg.fileLevel = rt.fileVar.Level()
	return cfg
}

func (rt *runtimeState) isClosingOrClosed() bool {
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	return rt.closing || rt.closed
}

func (rt *runtimeState) close() error {
	rt.closeMu.Lock()
	defer rt.closeMu.Unlock()
	rt.mu.Lock()
	if rt.closed {
		err := rt.closeErr
		rt.mu.Unlock()
		return err
	}
	rt.closing = true
	files := make([]*trackedFile, 0, len(rt.files))
	for file := range rt.files {
		files = append(files, file)
	}
	rt.mu.Unlock()

	captures, captureErr := rt.console.closeRuntime(rt)
	var closeErrors []error
	if captureErr != nil {
		closeErrors = append(closeErrors, captureErr)
	}
	for _, capture := range captures {
		if err := rt.console.write(capture.node, capture.data); err != nil {
			closeErrors = append(closeErrors, err)
		}
	}
	if len(captures) > 0 && rt.mainFile != nil {
		record := slog.NewRecord(time.Now(), slog.LevelError, "关闭时刷新未完成的控制台捕获", 0)
		record.AddAttrs(slog.Int("capture_count", len(captures)))
		record.AddAttrs(slog.String("tag", rt.config.tag))
		writer := slog.NewJSONHandler(lockedFileWriter{runtime: rt, file: rt.mainFile, allowClosing: true}, &slog.HandlerOptions{ReplaceAttr: shared.UnixTimeAttr})
		if err := writer.Handle(context.TODO(), record); err != nil {
			closeErrors = append(closeErrors, errors.Extend(err, "记录未完成捕获的关闭提示失败"))
		}
	}
	for _, file := range files {
		if err := file.file.Close(); err != nil {
			closeErrors = append(closeErrors, errors.Extend(err, "关闭日志文件失败，路径=%s", file.path))
		}
	}
	rt.mu.Lock()
	rt.closed = true
	rt.closing = false
	if len(closeErrors) > 0 {
		rt.closeErr = stderrors.Join(closeErrors...)
	}
	err := rt.closeErr
	rt.mu.Unlock()
	return err
}

// runtimeCapture 保存关闭运行时时需要刷新的捕获内容。
type runtimeCapture struct {
	node *loggerNode
	data []byte
}

var _ io.Writer = lockedFileWriter{}
