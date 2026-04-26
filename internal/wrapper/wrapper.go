package wrapper

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	defaultLogDir = ".knowlog/sessions" // 日志保存的根目录
	envFilePath   = ".env"              // 存放环境变量的文件
	agentBinPath  = "AGENT_BIN_PATH"    // 需要从 .env 中读取的键名
)

func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	//读取真实可执行文件路径
	agent, err := readAgentBinaryFromEnvFile(envFilePath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	//创建本次会话目录
	sessionDir, err := createSessionDir(defaultLogDir)
	if err != nil {
		fmt.Fprintf(stderr, "create session log directory failed: %v\n", err)
		return 1
	}

	//创建日志文件
	//在 terminal.log 记录子进程的标准输出和标准错误
	logFile, err := os.Create(filepath.Join(sessionDir, "terminal.log"))
	if err != nil {
		fmt.Fprintf(stderr, "create terminal log failed: %v\n", err)
		return 1
	}
	defer logFile.Close()

	//在 session.txt 记录元信息（命令、参数、启动时间、PID、结束时间、耗时、退出码等）
	metaFile, err := os.Create(filepath.Join(sessionDir, "session.txt"))
	if err != nil {
		fmt.Fprintf(stderr, "create session metadata failed: %v\n", err)
		return 1
	}
	defer metaFile.Close()

	//规范化参数
	agentArgs := normalizeArgs(args)

	//构造并启动子进程
	cmd := exec.Command(agent, agentArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = io.MultiWriter(stdout, logFile)
	cmd.Stderr = io.MultiWriter(stderr, logFile)

	startedAt := time.Now()
	fmt.Fprintf(metaFile, "command=%s\nargs=%q\nstarted_at=%s\n", agent, agentArgs, startedAt.Format(time.RFC3339))
	fmt.Fprintf(stdout, "KnowLog session: %s\n", sessionDir)

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(stderr, "start agent failed: %v\n", err)
		return 1
	}

	fmt.Fprintf(metaFile, "pid=%d\n", cmd.Process.Pid)

	err = cmd.Wait()
	finishedAt := time.Now()
	fmt.Fprintf(metaFile, "finished_at=%s\n", finishedAt.Format(time.RFC3339))
	fmt.Fprintf(metaFile, "duration=%s\n", finishedAt.Sub(startedAt).Round(time.Millisecond))

	if err == nil {
		fmt.Fprintln(metaFile, "exit_code=0")
		return 0
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		fmt.Fprintf(metaFile, "exit_code=%d\n", exitErr.ExitCode())
		return exitErr.ExitCode()
	}

	fmt.Fprintf(stderr, "wait agent failed: %v\n", err)
	fmt.Fprintf(metaFile, "error=%v\n", err)
	return 1
}

func readAgentBinaryFromEnvFile(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("%s not found; set %s in %s first", path, agentBinPath, path)
		}
		return "", fmt.Errorf("read %s failed: %v", path, err)
	}

	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) != agentBinPath {
			continue
		}

		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if value == "" {
			return "", fmt.Errorf("%s is empty in %s", agentBinPath, path)
		}

		return value, nil
	}

	return "", fmt.Errorf("%s is not set in %s", agentBinPath, path)
}

func normalizeArgs(args []string) []string {
	if len(args) > 0 && args[0] == "--" {
		return args[1:]
	}

	return args
}

func createSessionDir(root string) (string, error) {
	name := time.Now().Format("20060102-150405")
	sessionDir := filepath.Join(root, name)
	return sessionDir, os.MkdirAll(sessionDir, 0o755)
}
