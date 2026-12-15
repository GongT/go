package core

import (
	"os"
	"path"
	"strings"
	"sync"

	"github.com/gongt/go/internal/errors"
)

// tagSettings 保存当前进程级 DEBUG 标签规则及其解析状态。
var tagSettings = struct {
	sync.RWMutex
	raw      string
	patterns []string
	err      error
	explicit bool
}{}

func init() {
	tagSettings.raw = os.Getenv("DEBUG")
	tagSettings.patterns, tagSettings.err = parseTagPatterns(tagSettings.raw)
}

// ApplyTags 替换进程级 DEBUG 标签规则；规则验证失败时保留原设置。
func ApplyTags(value string) error {
	patterns, err := parseTagPatterns(value)
	if err != nil {
		return err
	}
	tagSettings.Lock()
	tagSettings.raw = value
	tagSettings.patterns = patterns
	tagSettings.err = nil
	tagSettings.explicit = true
	tagSettings.Unlock()
	return nil
}

func loadEnvironmentTags() error {
	tagSettings.RLock()
	explicit := tagSettings.explicit
	tagSettings.RUnlock()
	if explicit {
		tagSettings.RLock()
		defer tagSettings.RUnlock()
		return tagSettings.err
	}

	raw := os.Getenv("DEBUG")
	patterns, err := parseTagPatterns(raw)
	if err != nil {
		return err
	}
	tagSettings.Lock()
	if !tagSettings.explicit {
		tagSettings.raw = raw
		tagSettings.patterns = patterns
		tagSettings.err = nil
	}
	err = tagSettings.err
	tagSettings.Unlock()
	return err
}

// AppliedTags 返回当前生效的逗号分隔标签规则。
func AppliedTags() string {
	tagSettings.RLock()
	defer tagSettings.RUnlock()
	return tagSettings.raw
}

func parseTagPatterns(value string) ([]string, error) {
	var patterns []string
	for _, pattern := range strings.Split(value, ",") {
		pattern = strings.TrimSpace(pattern)
		if pattern == "" {
			continue
		}
		if _, err := path.Match(pattern, ""); err != nil {
			return nil, errors.Extend(err, "DEBUG标签通配符无效，模式=%s", pattern)
		}
		patterns = append(patterns, pattern)
	}
	return patterns, nil
}

func tagEnabledFor(node *loggerNode) bool {
	for current := node; current != nil; current = current.parent {
		switch current.override.Load() {
		case tagEnabled:
			return true
		case tagDisabled:
			return false
		}
	}
	tagSettings.RLock()
	defer tagSettings.RUnlock()
	if tagSettings.err != nil {
		return false
	}
	for _, pattern := range tagSettings.patterns {
		matched, err := path.Match(pattern, node.tag)
		if err == nil && matched {
			return true
		}
	}
	return false
}

// IsEnabled 按当前进程级 DEBUG 规则检查指定标签。
func IsEnabled(tag string) bool {
	return tagEnabledFor(&loggerNode{tag: tag})
}
