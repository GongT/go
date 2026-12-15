package fio

import (
	"syscall"

	"github.com/gongt/go/internal/errors"
	"golang.org/x/sys/unix"
)

// SetFileFlag 调用fcntl设置fd的flag状态
//   - fd: 文件描述符
//   - flag: 要设置的标志 @see [syscall.AF_ALG]
//   - value: true设置，false清除
func SetFileFlag(fd int, flag int, value bool) error {
	flags, err := unix.FcntlInt(uintptr(fd), syscall.F_GETFL, 0)
	if err != nil {
		return errors.Extend(err, "获取文件描述符%d的标志失败", fd).WithDetails("fd", fd, "flag", flag)
	}

	if value {
		if flags&flag != 0 { // 已经设置了
			return nil
		}
		if _, err := unix.FcntlInt(uintptr(fd), syscall.F_SETFL, flags|flag); err != nil {
			return errors.Extend(err, "设置文件描述符%d的标志%d失败", fd, flag).WithDetails("fd", fd, "flag", flag)
		}
	} else {
		if flags&flag == 0 { // 已经清除了
			return nil
		}
		if _, err := unix.FcntlInt(uintptr(fd), syscall.F_SETFL, flags&^flag); err != nil {
			return errors.Extend(err, "清除文件描述符%d的标志%d失败", fd, flag).WithDetails("fd", fd, "flag", flag)
		}
	}

	return nil
}

// SetNonBlocking 设置文件描述符的非阻塞标志
func SetNonBlocking(fd int, value bool) error {
	return SetFileFlag(fd, syscall.O_NONBLOCK, value)
}
