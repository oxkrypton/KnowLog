package cli

import (
	"flag"
	"fmt"
	"io"

	"knowlog/internal/wrapper"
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
	case "wrapper":
		return wrapper.Run(flags.Args()[1:], stdout, stderr)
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
  wrapper     start an agent and save its terminal output
`)
}
