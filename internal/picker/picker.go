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
// selection. survey.Select filters options as the user types and supports
// vim style arrow-key navigation; ESC or Ctrl-C aborts with ErrAborted.
//
// Prompts are written to stderr: the :cx wrapper evals stdout, so stdout must
// stay clean.
func SelectDir(names []string) (string, error) {
	if len(names) == 0 {
		return "", errors.New(`no directories configured, run "cx init" first`)
	}

	var selected string
	prompt := &survey.Select{
		Message: "Select a directory:",
		Options: names,
		VimMode: true,
	}
	if err := survey.AskOne(prompt, &selected, survey.WithStdio(os.Stdin, os.Stderr, os.Stderr)); err != nil {
		return "", err
	}
	return selected, nil
}
