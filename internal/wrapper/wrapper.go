package wrapper

import (
	"fmt"
	"io"
	"time"
)

const (
	defaultLogDir = ".knowlog/sessions" // 日志保存的根目录
	envFilePath   = ".env"              // 存放环境变量的文件
	agentBinKey   = "AGENT_BIN_PATH"    // 需要从 .env 中读取的键名
)

func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	//读取真实可执行文件路径
	agentBin, err := readAgentBinaryFromEnvFile(envFilePath)
	if err != nil {
		fmt.Fprintf(stderr, "load agent binary path failed: %v\n", err)
		return 1
	}

	//创建本次会话目录
	session, err := createSession(defaultLogDir)
	if err != nil {
		fmt.Fprintf(stderr, "create session failed: %v\n", err)
		return 1
	}
	defer session.Close()

	//规范化参数
	agentArgs := normalizeArgs(args)
	startedAt := time.Now()

	fmt.Fprintf(stdout, "KnowLog session: %s\n", session.Dir)
	fmt.Fprintf(session.Meta, "binary=%s\n", agentBin)
	fmt.Fprintf(session.Meta, "args=%q\n", agentArgs)
	fmt.Fprintf(session.Meta, "started_at=%s\n", startedAt.Format(time.RFC3339))

	//构造并启动子进程
	exitCode, err := runWrappedProcess(agentBin, agentArgs, session.TerminalLog)

	finishedAt := time.Now()
	fmt.Fprintf(session.Meta, "finished_at=%s\n", finishedAt.Format(time.RFC3339))
	fmt.Fprintf(session.Meta, "duration=%s\n", finishedAt.Sub(startedAt).Round(time.Millisecond))
	fmt.Fprintf(session.Meta, "exit_code=%d\n", exitCode)

	if err != nil {
		fmt.Fprintf(stderr, "run wrapped process failed: %v\n", err)
		fmt.Fprintf(session.Meta, "error=%v\n", err)
		return exitCode
	}

	return exitCode
}

func normalizeArgs(args []string) []string {
	if len(args) > 0 && args[0] == "--" {
		return args[1:]
	}

	return args
}
