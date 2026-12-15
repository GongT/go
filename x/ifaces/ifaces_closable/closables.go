package ifaces_closable

import (
	"io"

	"github.com/gongt/go/x/errors"
	"github.com/gongt/go/x/ifaces"
)

type closables struct {
	list []io.Closer
}

func NewClosables() *closables {
	return &closables{}
}

// Register 注册资源
func (c *closables) Register(r io.Closer) {
	c.list = append(c.list, r)
}

// Unregister 取消注册资源
func (c *closables) Unregister(r io.Closer) {
	for i, res := range c.list {
		if res == r {
			c.list = append(c.list[:i], c.list[i+1:]...)
			break
		}
	}
}

// Close 关闭所有注册的资源
func (c *closables) Close() error {
	var errs []error
	for _, r := range c.list {
		if err := close(r); err != nil {
			errs = append(errs, err)
		}
	}
	c.list = nil
	return errors.Concat(errs, "关闭资源时出错", true)
}

// Destroy 取消注册并关闭资源，即使没有在列表中注册也会关闭
func (c *closables) Destroy(r io.Closer) error {
	c.Unregister(r)
	return close(r)
}

func close(r io.Closer) error {
	if v, ok := r.(ifaces.Closable); ok {
		if v.IsClosed() {
			return nil
		}
	}
	return r.Close()
}
