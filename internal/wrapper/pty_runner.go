package wrapper

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"

	"github.com/creack/pty"
	"golang.org/x/term"
)

func runWrappedProcess(binaryPath string, args []string, terminalLog io.Writer) (int, error) {
	//启动二进制文件进程
	cmd := exec.Command(binaryPath, args...)
	cmd.Env = buildAgentEnv(os.Environ())

	//将标准输入设置为 raw 模式，适合交互程序
	restoreTerminal, err := enterRawMode()
	if err != nil {
		return 1, err
	}
	defer restoreTerminal()

	//放在伪终端(PTY)中运行 (解决某些 CLI 检测 stdout 是否为终端的问题)
	ptmx, err := pty.Start(cmd)
	if err != nil {
		return 1, fmt.Errorf("start process with pty failed: %w", err)
	}
	defer ptmx.Close()

	//同步终端窗口大小，适配 agent 对话界面
	if err := pty.InheritSize(os.Stdin, ptmx); err != nil {
		return 1, fmt.Errorf("inherit terminal size failed: %w", err)
	}

	stopWatchingSize := watchWindowSize(ptmx)
	defer stopWatchingSize()

	//第一个 goroutine: 将用户输入 copy 到 PTY 子进程
	go func() {
		_, _ = io.Copy(ptmx, os.Stdin)
	}()

	copyErrCh := make(chan error, 1)
	//第二个 goroutine: 将子进程的输出写到标准输出和 terminalLog（日志记录）
	go func() {
		_, err := io.Copy(io.MultiWriter(os.Stdout, terminalLog), ptmx)
		copyErrCh <- err
	}()

	//等待进程结束并处理错误
	waitErr := cmd.Wait()
	_ = ptmx.Close()
	copyErr := <-copyErrCh

	exitCode := 0
	if waitErr != nil {
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = 1
		}
	}

	if waitErr != nil {
		return exitCode, fmt.Errorf("process exited with error: %w", waitErr)
	}

	if copyErr != nil && !isExpectedPTYCloseError(copyErr) {
		return 1, fmt.Errorf("copy process output failed: %w", copyErr)
	}

	return exitCode, nil
}

func enterRawMode() (func(), error) {
	fd := int(os.Stdin.Fd())

	//检查 stdin 是否为终端
	if !term.IsTerminal(fd) {
		return nil, fmt.Errorf("stdin is not a terminal")
	}

	//用 term.MakeRaw 将终端设为原始模式（关闭行缓冲、回显等）
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return nil, fmt.Errorf("set terminal raw mode failed: %w", err)
	}

	return func() {
		_ = term.Restore(fd, oldState)
	}, nil
}

func watchWindowSize(ptmx *os.File) func() {
	sigwinch := make(chan os.Signal, 1)
	done := make(chan struct{})
	//监听 SIGWINCH 信号（窗口大小变化）
	signal.Notify(sigwinch, syscall.SIGWINCH)

	//过 goroutine 循环监听，每次收到信号就调用 pty.InheritSize 同步新尺寸到 PTY
	go func() {
		for {
			select {
			case <-sigwinch:
				_ = pty.InheritSize(os.Stdin, ptmx)
			case <-done:
				return
			}
		}
	}()

	//函数主动发送一次 SIGWINCH 到 channel，确保初始状态至少同步一次尺寸
	//(runWrappedProcess 中已显式调用，起兜底作用)
	sigwinch <- syscall.SIGWINCH

	//返回一个停止函数，用于停止信号监听并关闭 goroutine
	return func() {
		signal.Stop(sigwinch)
		close(done)
	}
}

/* 很多命令行程序（例如 htop、vim 等）
   会根据环境变量 TERM 来判断自己是否运行在一个真正的终端中。
   如果 TERM 未设置，或者被设为 "dumb"，
   这些程序通常会退化为纯文本模式，失去颜色、样式、交互能力。
   该函数的作用就是避免子进程进入这种“退化”状态：无论父进程的 TERM 是什么，
   只要不满足要求，就把它替换成一个功能完整的终端类型，
   从而骗过子进程，使其全力输出
*/
func buildAgentEnv(base []string) []string {
	//xterm-256color 是一个被广泛支持的终端描述，支持 256 色、光标移动等特性
	const fallbackTerm = "xterm-256color"

	env := make([]string, 0, len(base)+1)
	termFound := false

	//遍历原环境变量
	for _, item := range base {
		//提取 = 后面的值
		if strings.HasPrefix(item, "TERM=") {
			termFound = true

			value := strings.TrimPrefix(item, "TERM=")
			//如果值为空或为 "dumb"（通常由 Emacs 等非终端环境设置），就用fallbackTerm替换
			if value == "" || value == "dumb" {
				env = append(env, "TERM="+fallbackTerm)
			} else {
				env = append(env, item)
			}

			continue
		}

		env = append(env, item)
	}

	//兜底：原环境下完全没有 TERM
	if !termFound {
		env = append(env, "TERM="+fallbackTerm)
	}

	return env
}

func isExpectedPTYCloseError(err error) bool {
	return errors.Is(err, os.ErrClosed) || errors.Is(err, syscall.EIO)
}
