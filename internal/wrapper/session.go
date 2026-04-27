package wrapper

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Session struct {
	Dir    string
	RawLog *os.File
	Meta   *os.File
}

func createSession(root string) (*Session, error) {
	name := time.Now().Format("20060102-150405")
	sessionDir := filepath.Join(root, name)

	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		return nil, fmt.Errorf("create session directory failed: %w", err)
	}

	//创建日志文件
	//在 raw.log 记录子进程原始的标准输出和标准错误
	rawlLog, err := os.Create(filepath.Join(sessionDir, "raw.log"))
	if err != nil {
		return nil, fmt.Errorf("create raw log failed: %w", err)
	}

	//在 session.txt 记录元信息（命令、参数、启动时间、PID、结束时间、耗时、退出码等）
	meta, err := os.Create(filepath.Join(sessionDir, "session.txt"))
	if err != nil {
		_ = rawlLog.Close()
		return nil, fmt.Errorf("create session metadata failed: %w", err)
	}

	return &Session{
		Dir:    sessionDir,
		RawLog: rawlLog,
		Meta:   meta,
	}, nil
}

func (s *Session) Close() {
	if s == nil {
		return
	}

	if s.RawLog != nil {
		_ = s.RawLog.Close()
	}

	if s.Meta != nil {
		_ = s.Meta.Close()
	}
}
