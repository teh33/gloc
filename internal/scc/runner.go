package scc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
)

// Runner invokes scc with the user's streams.
type Runner struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

// Run counts source files under source and returns scc's exit code.
func (r Runner) Run(ctx context.Context, source string, args []string) (int, error) {
	binary, err := exec.LookPath("scc")
	if err != nil {
		return 1, fmt.Errorf("scc is required but was not found in PATH; install it with `brew install scc`")
	}
	commandArgs := append(append([]string{}, args...), source)
	cmd := exec.CommandContext(ctx, binary, commandArgs...)
	cmd.Stdin = r.Stdin
	cmd.Stdout = r.Stdout
	cmd.Stderr = r.Stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return exitErr.ExitCode(), nil
		}
		return 1, fmt.Errorf("run scc: %w", err)
	}
	return 0, nil
}
