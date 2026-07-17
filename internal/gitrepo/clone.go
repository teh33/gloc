package gitrepo

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Clone checks out a remote repository without retaining its Git metadata.
func Clone(ctx context.Context, repo Repository, destination string) error {
	args := []string{"clone", "--quiet", "--depth", "1", "--no-tags"}
	if repo.Ref != "" {
		args = append(args, "--branch", repo.Ref)
	}
	args = append(args, "--", repo.URL, destination)

	command := exec.CommandContext(ctx, "git", args...)
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	output, err := command.CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(output))
		if detail != "" {
			return fmt.Errorf("clone repository: %s", detail)
		}
		return fmt.Errorf("clone repository: %w", err)
	}
	if err := os.RemoveAll(destination + "/.git"); err != nil {
		return fmt.Errorf("remove Git metadata: %w", err)
	}
	return nil
}
