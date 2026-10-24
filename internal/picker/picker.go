// Package picker provides the interactive prompt used by cx, styled after
// the ssh-list project: a vim-mode fuzzy-filterable select.
package picker

import (
	"errors"
	"os"

	"github.com/AlecAivazis/survey/v2"
	"github.com/AlecAivazis/survey/v2/terminal"
)

// ErrAborted is returned when the user interrupts a prompt (Ctrl-C).
var ErrAborted = terminal.InterruptErr

// SelectDir shows a fuzzy-filterable list of directory names and returns the
// index of the selection into names. Returning an index rather than the name
// keeps duplicate names unambiguous: each option is a separate entry, and
// survey reports the original option index even while filtering.
//
// survey.Select filters options as the user types and supports vim style
// arrow-key navigation; ESC or Ctrl-C aborts with ErrAborted.
//
// Prompts are written to stderr: the :cx wrapper evals stdout, so stdout must
// stay clean.
func SelectDir(names []string) (int, error) {
	if len(names) == 0 {
		return -1, errors.New(`no directories configured, run "cx init" first`)
	}

	var answer survey.OptionAnswer
	prompt := &survey.Select{
		Message: "Select a directory:",
		Options: names,
		VimMode: true,
	}
	if err := survey.AskOne(prompt, &answer, survey.WithStdio(os.Stdin, os.Stderr, os.Stderr)); err != nil {
		return -1, err
	}
	if answer.Index < 0 || answer.Index >= len(names) {
		return -1, errors.New("selected index is out of range")
	}
	return answer.Index, nil
}
