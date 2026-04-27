package tail

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"knowlog/internal/agent"
)

type Handler func(raw []byte, event *agent.Event) error

type Options struct {
	Interval time.Duration
}

var ErrFileReplaced = errors.New("source file was replaced")

func Replay(path string, reader agent.Reader, handle Handler) (int64, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	offset, err := readLines(file, reader, handle)
	if err != nil {
		return offset, err
	}
	return offset, nil
}

func Follow(path string, offset int64, reader agent.Reader, handle Handler, opts Options) error {
	if opts.Interval <= 0 {
		opts.Interval = 200 * time.Millisecond
	}

	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	initialInfo, err := file.Stat()
	if err != nil {
		return err
	}
	lastModTime := initialInfo.ModTime()

	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return err
	}

	for {
		current, err := file.Seek(0, io.SeekCurrent)
		if err != nil {
			return err
		}

		next, err := readLines(file, reader, handle)
		if err != nil {
			return err
		}
		if next != current {
			offset = next
			continue
		}

		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if !os.SameFile(initialInfo, info) {
			return fmt.Errorf("%w: %s", ErrFileReplaced, path)
		}
		if info.Size() < offset || info.ModTime().Before(lastModTime) {
			if _, err := file.Seek(0, io.SeekStart); err != nil {
				return err
			}
			offset = 0
		}
		lastModTime = info.ModTime()

		time.Sleep(opts.Interval)
	}
}

func readLines(file *os.File, reader agent.Reader, handle Handler) (int64, error) {
	buffered := bufio.NewReader(file)

	for {
		line, err := buffered.ReadBytes('\n')
		if len(line) > 0 {
			line = bytes.TrimRight(line, "\n")
			line = bytes.TrimRight(line, "\r")
			event, parseErr := reader.ParseLine(line)
			if parseErr != nil {
				return 0, parseErr
			}
			if err := handle(append(line, '\n'), event); err != nil {
				return 0, err
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return 0, err
		}
	}

	return file.Seek(0, io.SeekCurrent)
}
