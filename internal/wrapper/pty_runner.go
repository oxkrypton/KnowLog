package wrapper

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/creack/pty"
)

func runWrappedProcess(binaryPath string, args []string, terminalLog io.Writer) (int, error) {
	cmd := exec.Command(binaryPath, args...)

	// Start the process inside a pseudo terminal. Many interactive agent CLIs
	// check whether stdout is a real terminal and exit if it is only a pipe.
	ptmx, err := pty.Start(cmd)
	if err != nil {
		return 1, fmt.Errorf("start process with pty failed: %w", err)
	}
	defer ptmx.Close()

	go func() {
		_, _ = io.Copy(ptmx, os.Stdin)
	}()

	copyErrCh := make(chan error, 1)
	go func() {
		_, err := io.Copy(io.MultiWriter(os.Stdout, terminalLog), ptmx)
		copyErrCh <- err
	}()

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

	if copyErr != nil && !errors.Is(copyErr, os.ErrClosed) {
		return 1, fmt.Errorf("copy process output failed: %w", copyErr)
	}

	return exitCode, nil
}
