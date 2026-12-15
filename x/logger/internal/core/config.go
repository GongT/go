package core

import (
	"log/slog"

	"github.com/gongt/go/internal/errors"
)

// Option 配置初始化或创建日志实例时使用的选项。
type Option func(*config) error

// config 保存日志运行时和实例的配置。
type config struct {
	store         string
	tag           string
	consoleLevel  slog.Level
	fileLevel     slog.Level
	consoleMode   levelMode
	fileMode      levelMode
	retention     int
	consoleEnable bool
}

type levelMode uint8

const (
	levelUnchanged levelMode = iota
	levelSet
	levelInherit
)

// ConsoleEnabled 设置控制台输出是否启用。
func ConsoleEnabled(enabled bool) Option {
	return func(cfg *config) error {
		cfg.consoleEnable = enabled
		return nil
	}
}

func defaultConfig() config {
	return config{
		consoleLevel:  slog.LevelInfo,
		fileLevel:     slog.LevelDebug,
		retention:     20,
		consoleEnable: true,
	}
}

// Store 设置主日志路径；末段无扩展名时按目录处理并使用 main.jsonl，有扩展名时按文件处理。
func Store(path string) Option {
	return func(cfg *config) error {
		cfg.store = path
		return nil
	}
}

// Tag 设置日志实例的标签。
func Tag(tag string) Option {
	return func(cfg *config) error {
		cfg.tag = tag
		return nil
	}
}

// Console 设置控制台输出的最低级别。
func Console(level slog.Leveler) Option {
	return func(cfg *config) error {
		if level == nil {
			return errors.NewAnonymous("控制台日志级别不能为空")
		}
		cfg.consoleLevel = level.Level()
		cfg.consoleMode = levelSet
		return nil
	}
}

// File 设置详细日志文件输出的最低级别。
func File(level slog.Leveler) Option {
	return func(cfg *config) error {
		if level == nil {
			return errors.NewAnonymous("文件日志级别不能为空")
		}
		cfg.fileLevel = level.Level()
		cfg.fileMode = levelSet
		return nil
	}
}

func InheritConsole() Option {
	return func(cfg *config) error {
		cfg.consoleMode = levelInherit
		return nil
	}
}

func InheritFile() Option {
	return func(cfg *config) error {
		cfg.fileMode = levelInherit
		return nil
	}
}

// Retain 设置保留的旧运行目录数量，不包括本次运行目录。
func Retain(count int) Option {
	return func(cfg *config) error {
		if count < 0 {
			return errors.NewAnonymous("日志保留数量不能小于0")
		}
		cfg.retention = count
		return nil
	}
}

// DisableConsole 禁用该实例的控制台输出。
func DisableConsole() Option {
	return func(cfg *config) error {
		cfg.consoleEnable = false
		return nil
	}
}
