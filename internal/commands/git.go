package commands

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
)

// isGitRepository checks if the directory is a git repository
func isGitRepository(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// gitCommit commits changes to the password store
func gitCommit(message string) error {
	if !isGitRepository(cfg.PassageDir) {
		return nil
	}

	if err := executeGit(cfg.PassageDir, []string{"add", "-A"}); err != nil {
		return err
	}

	return executeGit(cfg.PassageDir, []string{"commit", "-m", message})
}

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

func NewGitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "git [git-command-args...]",
		Short: "Execute a git command in the password store",
		Long:  "Execute a git command in the password store. This allows you to run any git command directly on the repository backing your password store.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := initComponents(); err != nil {
				return err
			}
			if len(args) == 0 {
				return fmt.Errorf("no git command specified")
			}
			return executeGit(cfg.PassageDir, args)
		},
	}

	cmd.AddCommand(newGitInitCmd())
	return cmd
}

func newGitInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize a git repository for the password store",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := initComponents(); err != nil {
				return err
			}

			if isGitRepository(cfg.PassageDir) {
				fmt.Println("Password store is already a git repository.")
				return nil
			}

			if err := executeGit(cfg.PassageDir, []string{"init"}); err != nil {
				return fmt.Errorf("failed to initialize git repository: %w", err)
			}

			if err := executeGit(cfg.PassageDir, []string{"config", "diff.age.textconv", "age -d -i " + cfg.IdentitiesFile}); err != nil {
				fmt.Printf("Warning: failed to configure age diff: %v\n", err)
			}

			if err := executeGit(cfg.PassageDir, []string{"add", "."}); err != nil {
				return fmt.Errorf("failed to add files: %w", err)
			}

			if err := executeGit(cfg.PassageDir, []string{"commit", "-m", "Initial commit of password store"}); err != nil {
				return fmt.Errorf("failed to commit: %w", err)
			}

			fmt.Println("Git repository initialized for password store.")
			return nil
		},
	}

	return cmd
}
