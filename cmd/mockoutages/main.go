// Command mockoutages serves Mock Outages on this computer, and helps to write challenges for it.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"unicode"
)

const usage = `Usage:
  mockoutages               open the website (flags: -port 9110, -no-browser)
  mockoutages new <id>      create a challenge folder to fill in
  mockoutages lint          check every challenge folder, without Docker
  mockoutages test [id...]  prove that challenges start broken and that solve.sh fixes them

Run it from the repository's folder.
`

const challengesDir = "challenges"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "mockoutages:", printable(err))
		}
		os.Exit(1)
	}
}

// printable drops control characters. Errors can quote a challenge, and a terminal obeys the codes in
// what it shows: they can rewrite the screen or hide text.
func printable(err error) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || unicode.IsPrint(r) {
			return r
		}
		return -1
	}, err.Error())
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 || args[0][0] == '-' {
		return serve(ctx, args)
	}
	switch cmd, rest := args[0], args[1:]; {
	case cmd == "new" && len(rest) == 1:
		return scaffold(rest[0])
	case cmd == "lint" && len(rest) == 0:
		return lint()
	case cmd == "test":
		return test(ctx, rest)
	}
	fmt.Fprint(os.Stderr, usage)
	return flag.ErrHelp
}
