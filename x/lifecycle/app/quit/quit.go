package quit

import (
	"io"
	"log"
	"os"

	"github.com/gongt/go/internal/myenv"
	"github.com/gongt/go/x/errors"
	"github.com/gongt/go/x/errors/errfmt"
	"github.com/gongt/go/x/lifecycle/app/internal"
)

var handler *quitHandler

type quitHandler struct {
	ch chan struct{}

	codeSet  bool
	exitCode int
	state    int
}

func ensure() *quitHandler {
	if handler == nil {
		handler = &quitHandler{
			ch:       make(chan struct{}),
			exitCode: -1,
			codeSet:  false,
		}
	}
	return handler
}

// Register 注册一个需要在退出时关闭的资源
func Register(r io.Closer) {
	internal.RegisterQuit(r)

}

// Unregister 取消注册此资源，不存在则忽略
func Unregister(r io.Closer) {
	internal.UnregisterQuit(r)
}

func cleanup() {
	internal.Mutex.Lock()
	defer internal.Mutex.Unlock()

	for _, r := range internal.GlobalRegistry {
		e := r.Close()
		r := errfmt.FormatErrorString(e, myenv.StderrIsTerminal)
		os.Stderr.WriteString(r)
	}

	internal.DangerCleanup()
}

// 此函数不返回，直接退出程序
//
// 清理依旧会执行
func (qu *quitHandler) exitNow(code int) {
	close(qu.ch)
	cleanup()
	// appQuit.codeSet = true 没必要
	qu.exitCode = code
	os.Exit(qu.exitCode)
}

func (qu *quitHandler) quitState(state int) {
	if qu.state > 0 {
		log.Printf("退出码管理器重复退出，当前state=%d，本次state=%d", qu.state, state)
	}
	qu.state = state
}

// Wait 由于ch在main退出时关闭，调用Wait应该没有什么意义？
func Wait() {
	qu := ensure()
	<-qu.ch
}

// MainFinish 可以在main()的最后调用此函数，等效于退出程序并返回0
func MainFinish() {
	qu := ensure()
	qu.quitState(1)
	qu.exitNow(0)
}

// Abort 立即错误退出
func Abort() {
	qu := ensure()
	qu.quitState(4)
	qu.exitNow(1)
}

// Finalize 在main()函数中使用defer AppQuit.Finalize()，可以捕获panic并打印错误信息
//
// 使用后可不再显式调用MainFinish()，但需确保设置过退出码
func Finalize() {
	qu := ensure()
	if r := recover(); r != nil {
		Fatal(r)
	} else if qu.codeSet {
		qu.quitState(2)
		cleanup()
		os.Exit(qu.exitCode)
	} else {
		log.Printf("退出码未设置，默认设为 1")
		qu.quitState(3)
		qu.exitNow(1)
	}
}

// Fatal 发生致命错误，打印错误信息并退出程序
func Fatal(e any) {
	qu := ensure()

	qu.quitState(-1)

	var code int

	r := errfmt.FormatErrorString(e, myenv.StderrIsTerminal)
	os.Stderr.WriteString(r)

	if err, ok := e.(error); ok {
		code, _ = errors.With(err).GetCode()
	}

	if code == 0 {
		code = 1
	}

	// log.Printf("最终退出码: %d\n", appQuit.exitCode)
	qu.exitNow(code)
}

// 设置退出码，强制覆盖之前的设置
func Overwrite(code int) {
	myenv.Assert(code >= 0, "退出码必须大于等于0")
	qu := ensure()
	qu.codeSet = true
	qu.exitCode = code
}

// 设置退出码，如果已经设置过，则不会覆盖
//
// 除非原来的是 0 且新的不是 0
func SetCode(code int) {
	myenv.Assert(code >= 0, "退出码必须大于等于0")
	qu := ensure()
	if !qu.codeSet {
		qu.codeSet = true
		qu.exitCode = code
	} else if qu.exitCode == 0 && code != 0 {
		qu.exitCode = code
	}
}
