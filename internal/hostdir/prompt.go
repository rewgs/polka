package hostdir

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// TerminalPrompter asks Resolve's questions on a terminal (or any reader/writer). It
// re-asks until it gets a valid answer, and returns an error if input ends first.
type TerminalPrompter struct {
	in  *bufio.Scanner
	out io.Writer
}

// NewTerminalPrompter returns a TerminalPrompter that reads answers from in and writes
// questions to out (typically os.Stdin and os.Stderr).
func NewTerminalPrompter(in io.Reader, out io.Writer) *TerminalPrompter {
	return &TerminalPrompter{in: bufio.NewScanner(in), out: out}
}

// ChooseBase lists candidates, numbered, and accepts either a number or a name.
func (p *TerminalPrompter) ChooseBase(host string, candidates []string) (string, error) {
	fmt.Fprintf(p.out, "No config found for host %q. Available configs:\n", host)
	for i, c := range candidates {
		fmt.Fprintf(p.out, "  %d) %s\n", i+1, c)
	}
	for {
		answer, err := p.ask("Which config to use as a base? ")
		if err != nil {
			return "", err
		}
		if n, err := strconv.Atoi(answer); err == nil && n >= 1 && n <= len(candidates) {
			return candidates[n-1], nil
		}
		if slices.Contains(candidates, answer) {
			return answer, nil
		}
		fmt.Fprintf(p.out, "Invalid choice %q.\n", answer)
	}
}

// ChooseAction accepts "use" or "copy" (or "u"/"c").
func (p *TerminalPrompter) ChooseAction(base, host string) (Action, error) {
	question := fmt.Sprintf("Use %q as-is, or copy it to create a new config for %q? [use/copy] ", base, host)
	for {
		answer, err := p.ask(question)
		if err != nil {
			return 0, err
		}
		switch strings.ToLower(answer) {
		case "use", "u":
			return Use, nil
		case "copy", "c":
			return Copy, nil
		}
		fmt.Fprintln(p.out, "Please enter 'use' or 'copy'.")
	}
}

func (p *TerminalPrompter) ask(question string) (string, error) {
	fmt.Fprint(p.out, question)
	if !p.in.Scan() {
		if err := p.in.Err(); err != nil {
			return "", err
		}
		return "", errors.New("no answer: input ended")
	}
	return strings.TrimSpace(p.in.Text()), nil
}
