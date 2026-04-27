package session

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Session struct {
	Dir      string
	RawLog   *os.File
	PlainLog *os.File
	Meta     *os.File
}

func Create(baseDir string, startedAt time.Time, sourcePath string) (*Session, error) {
	if baseDir == "" {
		baseDir = ".knowlog"
	}

	sessionName := fmt.Sprintf("%s-%09d", startedAt.Format("20060102-150405"), startedAt.Nanosecond())
	sessionDir := filepath.Join(baseDir, "sessions", sessionName)
	if err := os.MkdirAll(sessionDir, 0o755); err != nil {
		return nil, err
	}

	rawLog, err := os.OpenFile(filepath.Join(sessionDir, "raw.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	plainLog, err := os.OpenFile(filepath.Join(sessionDir, "plain.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		rawLog.Close()
		return nil, err
	}
	meta, err := os.OpenFile(filepath.Join(sessionDir, "session.txt"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		rawLog.Close()
		plainLog.Close()
		return nil, err
	}

	if _, err := fmt.Fprintf(meta, "source=%s\nstarted_at=%s\n", sourcePath, startedAt.Format(time.RFC3339)); err != nil {
		rawLog.Close()
		plainLog.Close()
		meta.Close()
		return nil, err
	}

	if err := updateCurrentLink(baseDir, sessionDir); err != nil {
		rawLog.Close()
		plainLog.Close()
		meta.Close()
		return nil, err
	}

	return &Session{
		Dir:      sessionDir,
		RawLog:   rawLog,
		PlainLog: plainLog,
		Meta:     meta,
	}, nil
}

func (s *Session) Close() error {
	var firstErr error
	for _, file := range []*os.File{s.RawLog, s.PlainLog, s.Meta} {
		if file == nil {
			continue
		}
		if err := file.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func updateCurrentLink(baseDir string, sessionDir string) error {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return err
	}

	absSessionDir, err := filepath.Abs(sessionDir)
	if err != nil {
		return err
	}

	linkPath := filepath.Join(baseDir, "current")
	if err := os.Remove(linkPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.Symlink(absSessionDir, linkPath)
}
