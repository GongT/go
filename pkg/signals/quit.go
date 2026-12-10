package signals

import (
	"io"
	"log"
	"os"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/pkg/errors"
	"github.com/gongt/go/pkg/errors/errfmt"
)

var AppQuit *quitHandler = New()

type quitHandler struct {
	ch chan struct{}

	codeSet  bool
	exitCode int
	state    int

	resources []io.Closer
}

func New() *quitHandler {
	return &quitHandler{
		ch:       make(chan struct{}),
		exitCode: -1,
		codeSet:  false,
	}
}

// Register 注册一个需要在退出时关闭的资源
func (h *quitHandler) Register(r io.Closer) {
	h.resources = append(h.resources, r)
}

// Unregister 取消注册此资源，不存在则忽略
func (h *quitHandler) Unregister(r io.Closer) {
	for i, res := range h.resources {
		if res == r {
			h.resources = append(h.resources[:i], h.resources[i+1:]...)
			break
		}
	}
}

func (h *quitHandler) cleanup() {
	for _, r := range h.resources {
		e := r.Close()
		r := errfmt.FormatError(e, myenv.StderrIsTerminal)
		os.Stderr.WriteString(r)
	}
}

// 此函数不返回，直接退出程序
func (h *quitHandler) exitImmediate(code int) {
	close(h.ch)
	h.cleanup()
	// h.codeSet = true 没必要
	h.exitCode = code
	os.Exit(h.exitCode)
}

func (h *quitHandler) quitState(state int) {
	if h.state > 0 {
		log.Printf("退出码管理器重复退出，当前state=%d，本次state=%d", h.state, state)
	}
	h.state = state
}

// Wait 由于ch在main退出时关闭，调用Wait应该没有什么意义？
func (h *quitHandler) Wait() {
	<-h.ch
}

// MainFinish 可以在main()的最后调用此函数，等效于退出程序并返回0
func (h *quitHandler) MainFinish() {
	h.quitState(1)
	h.exitImmediate(0)
}

// Abort 立即错误退出
func (h *quitHandler) Abort() {
	h.quitState(4)
	h.exitImmediate(1)
}

// Finalize 在main()函数中使用defer AppQuit.Finalize()，可以捕获panic并打印错误信息
//
// 使用后可不再显式调用MainFinish()，但需确保设置过退出码
func (h *quitHandler) Finalize() {
	if r := recover(); r != nil {
		AppQuit.Fatal(r)
	} else if h.codeSet {
		h.quitState(2)
		h.cleanup()
		os.Exit(h.exitCode)
	} else {
		log.Printf("退出码未设置，默认设为 1")
		h.quitState(3)
		h.exitImmediate(1)
	}
}

// Fatal 发生致命错误，打印错误信息并退出程序
func (h *quitHandler) Fatal(e any) {
	h.quitState(-1)

	var code int

	r := errfmt.FormatError(e, myenv.StderrIsTerminal)
	os.Stderr.WriteString(r)

	if err, ok := e.(error); ok {
		code, _ = errors.GetCode(err)
	}

	if code == 0 {
		code = 1
	}

	// log.Printf("最终退出码: %d\n", h.exitCode)
	h.exitImmediate(code)
}

// 设置退出码，强制覆盖之前的设置
func (h *quitHandler) Overwrite(code int) {
	myenv.Assert(code >= 0, "退出码必须大于等于0")
	h.codeSet = true
	h.exitCode = code
}

// 设置退出码，如果已经设置过，则不会覆盖
//
// 除非原来的是 0 且新的不是 0
func (h *quitHandler) Set(code int) {
	myenv.Assert(code >= 0, "退出码必须大于等于0")
	if !h.codeSet {
		h.codeSet = true
		h.exitCode = code
	} else if h.exitCode == 0 && code != 0 {
		h.exitCode = code
	}
}
