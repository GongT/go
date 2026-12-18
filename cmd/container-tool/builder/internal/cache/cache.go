package cache

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"os"
	"sync"
	"time"

	stacktrace "github.com/gongt/go/internal/std/stacktrace"
	"github.com/gongt/go/x/errors"
	"github.com/gongt/go/x/system/fsys"
	fpath "github.com/gongt/go/x/system/path"
)

type cacheEntry struct {
	Key    string `json:"key"`
	Access int64  `json:"access"` // 使用时间，单位为秒
	Update int64  `json:"update"` // 更新时间，单位为秒
	Extra  string `json:"extra"`
}

func (c *cacheEntry) Reset() {
	c.Access = 0
	c.Update = 0
	c.Extra = ""
}

// SyncFunc 定义了同步缓存的函数类型
//   - path: 缓存文件路径
//   - input: 输入数据
//   - prev: 上一次的缓存hash
//
// 返回值: 新的缓存hash和错误信息
type SyncFunc[T any] func(path *fpath.IPath, input T, prev string) (string, error)

type EnsureKind int

const (
	EnsureNone EnsureKind = iota // 不做任何确保
	EnsureDir                    // 确保为目录，如果不存在则创建一个空的
	EnsureFile                   // 确保不是目录，可能存在文件，可能不存在
)

type storeParent struct {
	BasePath *fpath.IPath

	Expires int64 // 缓存时间，单位为秒，可随时修改，不保存
	Ensure  EnsureKind
}

type StoreMetadata[T any] struct {
	storeParent
	mu sync.Mutex

	metaFile *fpath.IPath
	syncFunc SyncFunc[T]
	Entries  []cacheEntry `json:"entries"`
}

func NewCommonStore[T any](storeName string, syncFunc SyncFunc[T]) (*StoreMetadata[T], error) {
	var cachePath string
	cachePath = os.Getenv("SYSTEM_COMMON_CACHE")
	if cachePath == "" {
		return nil, errors.NewAnonymous("环境变量 SYSTEM_COMMON_CACHE 未设置")
	}
	basePath := fpath.INew(cachePath).Join(storeName)
	return NewStore(basePath, syncFunc)
}

func NewFastStore[T any](storeName string, syncFunc SyncFunc[T]) (*StoreMetadata[T], error) {
	var cachePath string
	cachePath = os.Getenv("SYSTEM_FAST_CACHE")
	if cachePath == "" {
		cachePath = os.Getenv("SYSTEM_COMMON_CACHE")
		if cachePath == "" {
			return nil, errors.NewAnonymous("环境变量 SYSTEM_FAST_CACHE 和 SYSTEM_COMMON_CACHE 都未设置")
		}
	}
	basePath := fpath.INew(cachePath).Join(storeName)
	return NewStore(basePath, syncFunc)
}

func NewStore[T any](basePath *fpath.IPath, syncFunc SyncFunc[T]) (*StoreMetadata[T], error) {
	metaFile := basePath.Join("metadata.json")
	r := &StoreMetadata[T]{
		BasePath: basePath,
		metaFile: metaFile,
		syncFunc: syncFunc,
		Ensure:   EnsureNone,
		Expires:  3600, // 默认缓存时间为1小时
		Entries:  []cacheEntry{},
	}

	if ss, err := os.Stat(metaFile.Raw()); err != nil {
		if os.IsNotExist(err) {
			fsys.EnsureDirExists(basePath)
		} else {
			return nil, errors.Extend(err, "系统调用stat失败: %s", metaFile)
		}
	} else if ss.IsDir() {
		return nil, errors.NewAnonymous("元数据文件是目录: %s", metaFile)
	} else {
		if fp, err := os.Open(metaFile.Raw()); err != nil {
			return nil, errors.Extend(err, "打开元数据文件失败: %s", metaFile)
		} else {
			defer fp.Close()
			if err := json.UnmarshalRead(fp, &r); err != nil {
				return nil, err
			}
		}
	}

	return r, nil
}

func (s *StoreMetadata[T]) Entry(key string) *cacheEntryReader {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.Entries {
		if s.Entries[i].Key == key {
			e := s.Entries[i]
			e.Access = time.Now().Unix()
			return &cacheEntryReader{entry: &e, parent: &s.storeParent}
		}
	}
	return &cacheEntryReader{entry: nil, parent: &s.storeParent}
}

func (s *StoreMetadata[T]) Remove(key string) {
	defer s.Save()

	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.Entries {
		if s.Entries[i].Key == key {
			s.Entries = append(s.Entries[:i], s.Entries[i+1:]...)
			return
		}
	}
}

func (s *StoreMetadata[T]) add(key string) *cacheEntry {
	e := cacheEntry{
		Key:    key,
		Access: time.Now().Unix(),
		Update: 0,
	}
	s.Entries = append(s.Entries, e)
	return &s.Entries[len(s.Entries)-1]
}

func (s *StoreMetadata[T]) Access(key string, input T) (*fpath.IPath, error) {
	defer s.Save()

	s.mu.Lock()
	defer s.mu.Unlock()

	entry := s.Entry(key)
	if ok, err := entry.Check(); ok {
		// 缓存有效
	} else if err != nil {
		return nil, err
	} else { // 缓存无效
		if entry.entry == nil {
			entry.entry = s.add(key)
		}

		newEx, err := s.syncFunc(entry.PathOf(), input, entry.entry.Extra) // 调用同步函数更新缓存
		if err != nil {
			return nil, stacktrace.EnsureTrace(err)
		}
		entry.entry.Extra = newEx
		entry.entry.Update = time.Now().Unix()
	}
	return entry.PathOf(), nil
}

func (s *StoreMetadata[T]) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	fp, err := os.Create(s.metaFile.Raw())
	if err != nil {
		return fsys.WrapFileSystemError(err, s.metaFile)
	}
	defer fp.Close()

	if err := json.MarshalWrite(fp, s, jsontext.WithIndent("\t")); err != nil {
		return fsys.WrapFileSystemError(err, s.metaFile)
	}
	return nil
}

func (s *StoreMetadata[T]) Close() error {
	return s.Save()
}
