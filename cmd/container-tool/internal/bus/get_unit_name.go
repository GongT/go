package bus

import (
	"fmt"

	"github.com/godbus/dbus/v5"
)

// GetUnitByPID 获取指定 PID 所属的 systemd unit 名称；传入 0 表示当前进程
func GetUnitByPID(pid uint32) (string, error) {
	conn, err := dbus.SystemBus()
	if err != nil {
		return "", fmt.Errorf("连接 SystemBus 失败: %w", err)
	}
	defer conn.Close()

	manager := conn.Object("org.freedesktop.systemd1", "/org/freedesktop/systemd1")

	// 1. 调用 GetUnitByPID 获取 Unit 的 D-Bus ObjectPath (传入 0 代表调用者自身)
	var unitPath dbus.ObjectPath
	err = manager.Call("org.freedesktop.systemd1.Manager.GetUnitByPID", 0, pid).Store(&unitPath)
	if err != nil {
		return "", fmt.Errorf("GetUnitByPID 失败: %w", err)
	}

	// 2. 从 Unit 对象读取 Id 属性，直接拿到原始 Unit 名称（避免手动反转义 ObjectPath）
	unitObj := conn.Object("org.freedesktop.systemd1", unitPath)
	val, err := unitObj.GetProperty("org.freedesktop.systemd1.Unit.Id")
	if err != nil {
		return "", fmt.Errorf("获取 Unit.Id 属性失败: %w", err)
	}

	var unitName string
	val.Store(&unitName)

	return unitName, nil
}
