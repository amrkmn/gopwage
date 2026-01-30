package commands

import (
	"fmt"
	"os"
	"os/exec"
)

// executeGit executes a git command in the specified directory
func executeGit(dir string, args []string) error {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git command failed: %w", err)
	}

	return nil
}
