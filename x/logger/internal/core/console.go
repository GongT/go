package core

import (
	"bytes"
	"io"
	"os"
	"sort"
	"sync"
	"sync/atomic"

	"github.com/gongt/go/internal/errors"
)

// consoleController 串行化控制台写入，并管理独占、排队和捕获状态。
type consoleController struct {
	mu       sync.Mutex
	cond     *sync.Cond
	writer   io.Writer
	owner    *loggerNode
	depth    int
	waiters  []uint64
	nextWait atomic.Uint64
	queue    []pendingConsole
	captures map[*loggerNode]*captureBuffer
}

// pendingConsole 保存等待独占结束后刷新的控制台输出。
type pendingConsole struct {
	node *loggerNode
	data []byte
}

// captureBuffer 保存一个日志节点捕获的控制台记录及记录数。
type captureBuffer struct {
	data    bytes.Buffer
	records int
}

var controller = newConsoleController(os.Stderr)

func newConsoleController(writer io.Writer) *consoleController {
	c := &consoleController{
		writer:   writer,
		captures: make(map[*loggerNode]*captureBuffer),
	}
	c.cond = sync.NewCond(&c.mu)
	return c
}

func (c *consoleController) write(node *loggerNode, data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if capture := c.captureForLocked(node); capture != nil {
		if capture.records >= maxCaptureRecords {
			return ErrCaptureLimit
		}
		_, err := capture.data.Write(data)
		if err != nil {
			return errors.Extend(err, "写入控制台捕获缓冲失败")
		}
		capture.records++
		return nil
	}
	if c.owner != nil && !isDescendantOrSelf(node, c.owner) {
		c.queue = append(c.queue, pendingConsole{node: node, data: append([]byte(nil), data...)})
		return nil
	}
	return c.writeLocked(data)
}

func (c *consoleController) writeLocked(data []byte) error {
	n, err := c.writer.Write(data)
	if err != nil {
		return errors.Extend(err, "写入标准错误输出失败")
	}
	if n != len(data) {
		return errors.Extend(io.ErrShortWrite, "写入标准错误输出不完整")
	}
	return nil
}

func (c *consoleController) captureForLocked(node *loggerNode) *captureBuffer {
	for current := node; current != nil; current = current.parent {
		if capture := c.captures[current]; capture != nil {
			return capture
		}
	}
	return nil
}

func (c *consoleController) capture(node *loggerNode) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if node.runtime != nil && node.runtime.isClosingOrClosed() {
		return ErrClosed
	}
	for captured := range c.captures {
		if isDescendantOrSelf(node, captured) || isDescendantOrSelf(captured, node) {
			return ErrCaptureConflict
		}
	}
	if c.owner != nil && (isDescendantOrSelf(node, c.owner) || isDescendantOrSelf(c.owner, node)) {
		return ErrCaptureConflict
	}
	if _, exists := c.captures[node]; exists {
		return ErrCaptureConflict
	}
	c.captures[node] = &captureBuffer{}
	return nil
}

func (c *consoleController) clear(node *loggerNode) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if node.runtime != nil && node.runtime.isClosingOrClosed() {
		return ErrClosed
	}
	capture := c.captures[node]
	if capture == nil {
		return errors.NewAnonymous("当前日志实例未启用捕获")
	}
	capture.data.Reset()
	capture.records = 0
	return nil
}

func (c *consoleController) buffer(node *loggerNode) []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	capture := c.captures[node]
	if capture == nil {
		return nil
	}
	return append([]byte(nil), capture.data.Bytes()...)
}

func (c *consoleController) finishCapture(node *loggerNode, flush bool) error {
	c.mu.Lock()
	if node.runtime != nil && node.runtime.isClosingOrClosed() {
		c.mu.Unlock()
		return ErrClosed
	}
	capture := c.captures[node]
	if capture == nil {
		c.mu.Unlock()
		return errors.NewAnonymous("当前日志实例未启用捕获")
	}
	data := append([]byte(nil), capture.data.Bytes()...)
	delete(c.captures, node)
	if !flush {
		c.mu.Unlock()
		return nil
	}
	if c.owner != nil && !isDescendantOrSelf(node, c.owner) {
		c.queue = append(c.queue, pendingConsole{node: node, data: data})
		c.mu.Unlock()
		return nil
	}
	err := c.writeLocked(data)
	c.mu.Unlock()
	return err
}

func (c *consoleController) acquire(node *loggerNode) error {
	c.mu.Lock()
	if node.runtime != nil && node.runtime.isClosingOrClosed() {
		c.mu.Unlock()
		return ErrClosed
	}
	if c.owner == node {
		c.depth++
		c.mu.Unlock()
		return nil
	}
	if c.captureConflictLocked(node) {
		c.mu.Unlock()
		return ErrCaptureConflict
	}
	if c.owner == nil && len(c.waiters) == 0 {
		c.owner = node
		c.depth = 1
		c.mu.Unlock()
		return nil
	}
	waiter := c.nextWait.Add(1)
	c.waiters = append(c.waiters, waiter)
	for c.owner != nil || len(c.waiters) == 0 || c.waiters[0] != waiter {
		c.cond.Wait()
		if node.runtime != nil && node.runtime.isClosingOrClosed() {
			c.removeWaiterLocked(waiter)
			c.cond.Broadcast()
			c.mu.Unlock()
			return ErrClosed
		}
	}
	if c.captureConflictLocked(node) {
		c.removeWaiterLocked(waiter)
		c.cond.Broadcast()
		c.mu.Unlock()
		return ErrCaptureConflict
	}
	c.waiters = c.waiters[1:]
	c.owner = node
	c.depth = 1
	c.mu.Unlock()
	return nil
}

func (c *consoleController) release(node *loggerNode) error {
	c.mu.Lock()
	if c.owner != node {
		c.mu.Unlock()
		return ErrNotOwner
	}
	c.depth--
	if c.depth > 0 {
		c.mu.Unlock()
		return nil
	}
	queue := c.queue
	c.queue = nil
	var writeErr error
	for _, pending := range queue {
		if err := c.writeLocked(pending.data); err != nil {
			writeErr = errors.Join(writeErr, err)
		}
	}
	c.owner = nil
	c.cond.Broadcast()
	c.mu.Unlock()
	return writeErr
}

func (c *consoleController) captureConflictLocked(node *loggerNode) bool {
	for captured := range c.captures {
		if isDescendantOrSelf(node, captured) || isDescendantOrSelf(captured, node) {
			return true
		}
	}
	return false
}

func (c *consoleController) removeWaiterLocked(waiter uint64) {
	for i, candidate := range c.waiters {
		if candidate == waiter {
			c.waiters = append(c.waiters[:i], c.waiters[i+1:]...)
			return
		}
	}
}

func (c *consoleController) closeRuntime(rt *runtimeState) ([]runtimeCapture, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var captures []runtimeCapture
	for node, capture := range c.captures {
		if node.runtime != rt {
			continue
		}
		captures = append(captures, runtimeCapture{node: node, data: append([]byte(nil), capture.data.Bytes()...)})
		delete(c.captures, node)
	}
	c.cond.Broadcast()
	sort.Slice(captures, func(i, j int) bool {
		return captures[i].node.id < captures[j].node.id
	})
	return captures, nil
}

func isDescendantOrSelf(node, ancestor *loggerNode) bool {
	for current := node; current != nil; current = current.parent {
		if current == ancestor {
			return true
		}
	}
	return false
}
