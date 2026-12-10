package sd

import (
	"context"
	"fmt"
	"net"
	"os"
	"strings"

	sdbus "github.com/coreos/go-systemd/v22/dbus"
	"github.com/goforj/godump"
	"github.com/gongt/go/cmd/container-tool/internal/bus"
	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/pkg/errors"
	"github.com/gongt/go/pkg/fsys/fpath"
	"github.com/gongt/go/pkg/logger"
	"github.com/gongt/go/pkg/syscalls"
)

type ListenFds struct {
	Count int      // LISTEN_FDS
	Pid   int      // LISTEN_PID
	Names []string // LISTEN_FDNAMES | 由对应socket unit的FileDescriptorName=指定
}

type Watchdog struct {
	Pid        int    // WATCHDOG_PID
	IntervalUs uint64 // WATCHDOG_USEC 微秒
}

type directoryPaths struct {
	Runtime    *fpath.IPath // RUNTIME_DIRECTORY
	Config     *fpath.IPath // CONFIGURATION_DIRECTORY
	State      *fpath.IPath // STATE_DIRECTORY
	Cache      *fpath.IPath // CACHE_DIRECTORY
	Logs       *fpath.IPath // LOGS_DIRECTORY
	Creds      *fpath.IPath // CREDENTIALS_DIRECTORY
	XdgRuntime *fpath.IPath // XDG_RUNTIME_DIR - 只在用户管理器的环境下存在
}

type journalInfo struct {
	Stream    string // JOURNAL_STREAM - stdout 或 stderr 接到 journal 时，包含对应连接 FD 的 device/inode 信息；仅检查变量是否存在并不足以确认 FD 仍接到 journal。
	Namespace string // LOG_NAMESPACE - 配置 LogNamespace= 时，所选日志 namespace 的名称。
}

type SystemdExecution struct {
	unitName            // unit名称，需要在unit文件中用 Environment="UNIT_NAME=%n" 指定
	InvocationID string // INVOCATION_ID
	Pid          int    // MAINPID - 主进程的 PID，只在reload等情况下存在
	UnitState    string // SERVICE_RESULT - unit停止状态
	Reason       string // EXIT_CODE - 退出原因 （killed、exited、dumped）
	Status       string // EXIT_STATUS - 退出状态码或三字母信号名
}

type triggerInfo struct {
	unitName // TRIGGER_UNIT - 触发的 unit 名称

	// Path 变量
	Path string // TRIGGER_PATH - 触发的路径

	// Timer 变量
	Realtime  uint64 // TRIGGER_TIMER_REALTIME_USEC - 定时器触发的绝对时间，微秒
	Monotonic uint64 // TRIGGER_TIMER_MONOTONIC_USEC - 定时器触发的相对时间，微秒
}

type ExecuteContext struct {
	IsSystemd     bool // 是否在systemd环境下运行，如果为false则其他字段均无意义（例如从终端直接运行）
	IsUserManager bool // systemd是用户管理器（--user），判断 MANAGERPID，注意不影响当前用户是root

	NotifySocket     string // NOTIFY_SOCKET
	DebugInvocation  bool   // DEBUG_INVOCATION - 服务设置了RestartMode=debug，自动重启时设为true
	IsControlProcess bool   // SYSTEMD_EXEC_PID == self pid

	Main SystemdExecution

	// 当被 path、timer 触发时，记录触发信息
	//
	// 触发信息不准确，仅用于提示性操作（例如日志、判断是否被触发），不可依赖Unit之类的值
	Trigger *triggerInfo
	// 当此服务被其他 unit 的 OnSuccess、OnFailure 等触发时，记录触发原因
	//
	// 其中 MONITOR_SERVICE_RESULT、MONITOR_EXIT_CODE、MONITOR_EXIT_STATUS、MONITOR_INVOCATION_ID、MONITOR_UNIT 填入结构体对应字段中
	//
	// 触发信息不准确，仅用于提示性操作（例如日志、判断是否被触发），不可依赖Unit之类的值
	Monitor *SystemdExecution

	Dirs directoryPaths

	Listen   *ListenFds // 如果进程是被 socket activation 拉起，存在此属性
	Watchdog *Watchdog  // 如果服务启用了看门狗，存在此属性

	Journal journalInfo

	ctx    context.Context
	cancel context.CancelFunc
	dbus   *sdbus.Conn
}

// 单例，创建本身是破坏性的，会删除相关环境变量
var instance *ExecuteContext

func Context() *ExecuteContext {
	if instance == nil {
		var e error
		instance, e = CreateContext()
		if e != nil {
			godump.Dump(instance)
			panic(e)
		}
	}
	return instance
}

// CreateContext 创建并返回一个新的 Context 实例
//
// 检测各个环境变量
//
// 对于缺少UNIT_NAME的情况，尝试调用 systemd API
func CreateContext() (*ExecuteContext, error) {
	if instance != nil {
		return instance, nil
	}

	var ok bool

	ctxx, cancel := context.WithCancel(context.Background())
	instance = &ExecuteContext{
		ctx:    ctxx,
		cancel: cancel,
	}

	// 首先判断是否是unit
	uName, _ := popEnv("UNIT_NAME") // 最强的证据: 环境变量中存在 UNIT_NAME 且非空
	if uName == "" {
		logger.DLogF("systemd", "UNIT_NAME 环境变量缺失")
		// 其次 SYSTEMD_EXEC_PID 等于自身
		sdExecPid, ok := lookupEnvNum("SYSTEMD_EXEC_PID")
		myPid := os.Getpid()
		logger.DLogF("systemd", "SYSTEMD_EXEC_PID: %d, 当前进程: %d", sdExecPid, myPid)
		if ok && sdExecPid == myPid {
			var err error
			instance.IsControlProcess = true

			// 尝试获取unit name
			uName, err = bus.GetUnitByPID(0)
			if err != nil {
				return instance, errors.Extend(err, "获取 unit 名称失败")
			}
			if uName == "" {
				return instance, errors.NewAnonymous("获取 unit 名称为空")
			}
			logger.DLogF("systemd", "获取到 unit 名称: %s", uName)
		} else {
			logger.DLogF("systemd", "当前进程不是控制进程，认为当前程序不是systemd服务")
			return instance, nil
		}
	} else {
		logger.DLogF("systemd", "UNIT_NAME 环境变量: %s", uName)
	}

	instance.IsSystemd = true

	instance.NotifySocket, _ = os.LookupEnv("NOTIFY_SOCKET")
	debugInv, ok := os.LookupEnv("DEBUG_INVOCATION")
	instance.DebugInvocation = ok && debugInv != ""

	mgrPid, _ := lookupEnvNum("MANAGERPID")
	instance.IsUserManager = mgrPid > 0

	// 设置 IsControlProcess ，上面可能已经设置过，所以先判断
	if !instance.IsControlProcess {
		sdExecPid, ok := lookupEnvNum("SYSTEMD_EXEC_PID")
		instance.IsControlProcess = ok && sdExecPid == os.Getpid()
	}

	// Main 进程相关信息
	instance.Main.Unit = uName
	instance.Main.InvocationID, ok = os.LookupEnv("INVOCATION_ID")
	if !ok || instance.Main.InvocationID == "" {
		return instance, errors.NewAnonymous("INVOCATION_ID 环境变量缺失")
	}
	instance.Main.Pid = getEnvNum("MAINPID")
	instance.Main.UnitState = os.Getenv("SERVICE_RESULT")
	instance.Main.Reason = os.Getenv("EXIT_CODE")
	instance.Main.Status = os.Getenv("EXIT_STATUS")

	// trigger 相关信息
	if triggerUnit, ok := os.LookupEnv("TRIGGER_UNIT"); ok {
		instance.Trigger = &triggerInfo{
			Unit: triggerUnit,
		}
		instance.Trigger.Path = os.Getenv("TRIGGER_PATH")
		instance.Trigger.Realtime, _ = lookupEnvNum64("TRIGGER_TIMER_REALTIME_USEC")
		instance.Trigger.Monotonic, _ = lookupEnvNum64("TRIGGER_TIMER_MONOTONIC_USEC")
	}

	// monitor 相关信息
	if monitorUnit, ok := os.LookupEnv("MONITOR_UNIT"); ok {
		instance.Monitor = &SystemdExecution{
			Unit: monitorUnit,
		}
		instance.Monitor.Reason = os.Getenv("MONITOR_EXIT_CODE")
		instance.Monitor.Status = os.Getenv("MONITOR_EXIT_STATUS")
		instance.Monitor.InvocationID = os.Getenv("MONITOR_INVOCATION_ID")
		instance.Monitor.UnitState = os.Getenv("MONITOR_SERVICE_RESULT")
	}

	// 各种目录
	instance.Dirs.Runtime = envDirectory("RUNTIME_DIRECTORY")
	instance.Dirs.Config = envDirectory("CONFIGURATION_DIRECTORY")
	instance.Dirs.Cache = envDirectory("CACHE_DIRECTORY")
	instance.Dirs.State = envDirectory("STATE_DIRECTORY")
	instance.Dirs.Logs = envDirectory("LOGS_DIRECTORY")
	instance.Dirs.Creds = envDirectory("CREDENTIALS_DIRECTORY")
	instance.Dirs.XdgRuntime = envDirectory("XDG_RUNTIME_DIR")

	// Socket Activation 相关信息
	fds := getEnvNum("LISTEN_FDS")
	if fds > 0 {
		instance.Listen = &ListenFds{
			Count: fds,
		}
		instance.Listen.Pid = getEnvNum("LISTEN_PID")
		str := os.Getenv("LISTEN_FDNAMES")
		if str != "" {
			instance.Listen.Names = strings.Split(str, ":")
		}
	}

	// 看门狗
	usec := getEnvNum64("WATCHDOG_USEC")
	if usec > 0 {
		instance.Watchdog = &Watchdog{
			Pid:        getEnvNum("WATCHDOG_PID"),
			IntervalUs: usec,
		}
	}

	// 日志
	instance.Journal.Namespace = os.Getenv("LOG_NAMESPACE")
	instance.Journal.Stream = os.Getenv("JOURNAL_STREAM")

	/* 检查冲突 */
	if instance.NotifySocket == "" {
		if !IsLifecycle() {
			return instance, errors.NewAnonymous("NOTIFY_SOCKET 环境变量缺失，可能忘记设置Type=notify？")
		} // else - 非主进程，没有是正常的
	}

	return instance, nil
}

// IsLifecycle 判断当前进程是否为生命周期程序（除了ExecStart）
func IsLifecycle() bool {
	return instance.Main.Pid > 0 || instance.Main.Status != ""
}

func Close() {
	instance.cancel()
	if instance.dbus != nil {
		instance.dbus.Close()
	}
	instance = nil
}

func GetBus() (*sdbus.Conn, error) {
	if instance.dbus == nil {
		var d *sdbus.Conn
		var err error

		if instance.IsSystemd {
			if instance.IsUserManager {
				d, err = sdbus.NewUserConnectionContext(instance.ctx)
			} else {
				d, err = sdbus.NewSystemConnectionContext(instance.ctx)
			}
		} else {
			if os.Getuid() == 0 {
				d, err = sdbus.NewSystemConnectionContext(instance.ctx)
			} else {
				d, err = sdbus.NewUserConnectionContext(instance.ctx)
			}
		}
		if err != nil {
			return nil, err
		}
		instance.dbus = d
	}
	return instance.dbus, nil
}

// envDirectory 获取各种目录变量的第一个路径
func envDirectory(key string) *fpath.IPath {
	value := os.Getenv(key)
	if value == "" {
		return nil
	}
	idx := strings.Index(value, ":")
	if idx != -1 {
		return fpath.INew(value[:idx])
	}
	return fpath.INew(value)
}

func Notify(state ...string) error {
	if !myenv.IsDebug {
		for _, s := range state {
			if !strings.Contains(s, "=") {
				panic(fmt.Sprintf("systemd状态必须包含 '=': %s", s))
			}
			if strings.Contains(s, "\n") {
				panic(fmt.Sprintf("systemd状态不能包含换行符: %s", s))
			}
		}
	}

	if instance.NotifySocket == "" {
		if instance.IsSystemd && !IsLifecycle() {
			panic("此时不应调用Notify")
		}
		fmt.Fprintf(os.Stderr, "\x1b[2m[sdnotify] %s\x1b[0m\n", state)
		return nil
	}

	socketAddr := &net.UnixAddr{
		Name: instance.NotifySocket,
		Net:  "unixgram",
	}

	conn, err := net.DialUnix(socketAddr.Net, nil, socketAddr)
	if err != nil {
		return err
	}
	defer conn.Close()

	for _, s := range state {
		if _, err = conn.Write([]byte(s)); err != nil {
			return err
		}
		conn.Write([]byte("\n"))
	}
	return nil
}

// TrimEnv 返回一个环境变量 副本，它删除了systemd相关环境变量（除了路径相关的），如果提供了addition也覆盖进去
//
// 不会修改当前进程环境
func TrimEnv() []string {
	results := syscalls.EnvironUnset(os.Environ(),
		// "UNIT_NAME", 已被pop，无需再删
		"INVOCATION_ID",
		"MAINPID",
		"SERVICE_RESULT",
		"SYSTEMD_EXEC_PID",
		"EXIT_CODE",
		"EXIT_STATUS",
		"TRIGGER_UNIT",
		"TRIGGER_PATH",
		"TRIGGER_TIMER_REALTIME_USEC",
		"TRIGGER_TIMER_MONOTONIC_USEC",
		"MONITOR_UNIT",
		"MONITOR_EXIT_CODE",
		"MONITOR_EXIT_STATUS",
		"MONITOR_INVOCATION_ID",
		"MONITOR_SERVICE_RESULT",
		"LISTEN_FDS",
		"LISTEN_PID",
		"LISTEN_FDNAMES",
		"WATCHDOG_USEC",
		"WATCHDOG_PID",
		"LOG_NAMESPACE",
		"JOURNAL_STREAM",
		"NOTIFY_SOCKET",
		"DEBUG_INVOCATION",

		// 以下是没用到的
		"MANAGERPID",
		"MANAGERPIDFDID",
		"MAINPIDFDID",
		"LISTEN_PIDFDID",
		"PIDFILE",
		"REMOTE_ADDR",
		"REMOTE_PORT",
		"SO_COOKIE",
		"MEMORY_PRESSURE_WATCH",
		"MEMORY_PRESSURE_WRITE",
		"CPU_PRESSURE_WATCH",
		"CPU_PRESSURE_WRITE",
		"IO_PRESSURE_WATCH",
		"IO_PRESSURE_WRITE",
		"FDSTORE",
	)

	return results
}
