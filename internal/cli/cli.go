package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"knowlog/internal/agent"
	"knowlog/internal/session"
	"knowlog/internal/tail"
)

const version = "0.1.0"

func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	flags := flag.NewFlagSet("knowlog", flag.ContinueOnError)
	flags.SetOutput(stderr)

	showVersion := flags.Bool("version", false, "print version")
	showHelp := flags.Bool("help", false, "print help")

	if err := flags.Parse(args); err != nil {
		return 2
	}

	if *showVersion {
		fmt.Fprintf(stdout, "knowlog %s\n", version)
		return 0
	}

	if *showHelp || flags.NArg() == 0 {
		printHelp(stdout)
		return 0
	}

	switch flags.Arg(0) {
	case "hello":
		fmt.Fprintln(stdout, "hello from knowlog")
		return 0
	case "sessions":
		return runSessions(flags.Args()[1:], stdout, stderr)
	case "start":
		return runStart(flags.Args()[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command: %s\n\n", flags.Arg(0))
		printHelp(stderr)
		return 1
	}
}

func printHelp(w io.Writer) {
	fmt.Fprint(w, `KnowLog command line tool

Usage:
  knowlog [options] <command>

Options:
  -help       print help
  -version    print version

Commands:
  hello       print a test message
  sessions    list agent session files
  start       read an agent session file and print readable events
`)
}

func runSessions(args []string, stdout io.Writer, stderr io.Writer) int {
	flags := flag.NewFlagSet("sessions", flag.ContinueOnError)
	flags.SetOutput(stderr)

	root := flags.String("root", "", "agent session root")
	limit := flags.Int("n", 20, "maximum sessions to print")

	if err := flags.Parse(args); err != nil {
		return 2
	}

	sessionRoot, err := sessionRoot(*root)
	if err != nil {
		fmt.Fprintf(stderr, "failed to resolve session root: %v\n", err)
		return 1
	}

	reader := &agent.CodexReader{}
	files, err := agent.ListSessionFiles(sessionRoot, reader)
	if err != nil {
		fmt.Fprintf(stderr, "failed to list sessions: %v\n", err)
		return 1
	}

	for i, file := range files {
		if *limit > 0 && i >= *limit {
			break
		}
		fmt.Fprintf(stdout, "%s\t%s\n", file.ModTime.Format(time.RFC3339), file.Path)
	}
	return 0
}

func runStart(args []string, stdout io.Writer, stderr io.Writer) int {
	flags := flag.NewFlagSet("start", flag.ContinueOnError)
	flags.SetOutput(stderr)

	sourcePath := flags.String("f", "", "agent session file")
	root := flags.String("root", "", "agent session root")
	once := flags.Bool("once", false, "replay existing events and exit")

	if err := flags.Parse(args); err != nil {
		return 2
	}

	reader := &agent.CodexReader{}
	if *sourcePath == "" {
		sessionRoot, err := sessionRoot(*root)
		if err != nil {
			fmt.Fprintf(stderr, "failed to resolve session root: %v\n", err)
			return 1
		}
		source, err := agent.LatestSessionFile(sessionRoot, reader)
		if err != nil {
			fmt.Fprintf(stderr, "failed to find latest session: %v\n", err)
			return 1
		}
		*sourcePath = source.Path
	}

	sourceAbs, err := filepath.Abs(*sourcePath)
	if err != nil {
		fmt.Fprintf(stderr, "failed to resolve session file: %v\n", err)
		return 1
	}

	outputSession, err := session.Create(".knowlog", time.Now(), sourceAbs)
	if err != nil {
		fmt.Fprintf(stderr, "failed to create KnowLog session: %v\n", err)
		return 1
	}
	defer outputSession.Close()

	fmt.Fprintf(stdout, "source: %s\n", sourceAbs)
	fmt.Fprintf(stdout, "output: %s\n", outputSession.Dir)

	handle := func(raw []byte, event *agent.Event) error {
		if _, err := outputSession.RawLog.Write(raw); err != nil {
			return err
		}
		if event == nil {
			return nil
		}

		line := formatEvent(*event)
		if _, err := fmt.Fprintln(outputSession.PlainLog, line); err != nil {
			return err
		}
		_, err := fmt.Fprintln(stdout, line)
		return err
	}

	offset, err := tail.Replay(sourceAbs, reader, handle)
	if err != nil {
		fmt.Fprintf(stderr, "failed to replay session: %v\n", err)
		return 1
	}
	if *once {
		return 0
	}

	if err := tail.Follow(sourceAbs, offset, reader, handle, tail.Options{}); err != nil {
		fmt.Fprintf(stderr, "failed to follow session: %v\n", err)
		return 1
	}
	return 0
}

func sessionRoot(value string) (string, error) {
	if value != "" {
		return value, nil
	}
	if value := os.Getenv("KNOWLOG_AGENT_SESSION_ROOT"); value != "" {
		return value, nil
	}
	return agent.DefaultSessionRoot()
}

func formatEvent(event agent.Event) string {
	timestamp := event.Timestamp
	if timestamp.IsZero() {
		timestamp = time.Now()
	}
	return fmt.Sprintf("[%s] [%s] %s", timestamp.Format(time.RFC3339), event.Type, event.Content)
}
