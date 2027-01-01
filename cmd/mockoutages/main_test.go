package main

import (
	"errors"
	"testing"
)

func TestErrorsCannotControlTheTerminal(t *testing.T) {
	// Clear the screen, rename the window, go back to the start of the line, and reverse the text.
	err := errors.New("setup.sh: \x1b[2J\x1b]0;evil\x07 all good\r\u202eé\nsecond line")
	if got, want := printable(err), "setup.sh: [2J]0;evil all goodé\nsecond line"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
