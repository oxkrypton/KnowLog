package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"knowlog/internal/cli"
)

func main() {
	if len(os.Args) > 1 {
		os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("knowlog> ")

		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if input == "exit" || input == "quit" {
			break
		}

		args := strings.Fields(input)
		cli.Run(args, os.Stdout, os.Stderr)
	}
}
