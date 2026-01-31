package commands

import (
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"os/exec"
)

func NewEditCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:               "edit [name]",
		Short:             "Edit a password with $EDITOR",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completePasswords,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			data, err := storeInst.Show(name)
			if err != nil {
				return err
			}

			editor := os.Getenv("EDITOR")
			if editor == "" {
				editors := []string{"nvim", "vim", "vi", "nano", "notepad", "code"}
				for _, e := range editors {
					if path, err := exec.LookPath(e); err == nil {
						editor = path
						break
					}
				}
				if editor == "" {
					editor = "vi"
				}
			}

			tmpFile, err := os.CreateTemp("", "passage-edit-*")
			if err != nil {
				return fmt.Errorf("failed to create temp file: %w", err)
			}
			defer os.Remove(tmpFile.Name())

			if _, err := tmpFile.Write(data); err != nil {
				return fmt.Errorf("failed to write temp file: %w", err)
			}
			tmpFile.Close()

			editCmd := exec.Command(editor, tmpFile.Name())
			editCmd.Stdin = os.Stdin
			editCmd.Stdout = os.Stdout
			editCmd.Stderr = os.Stderr

			if err := editCmd.Run(); err != nil {
				return fmt.Errorf("editor failed: %w", err)
			}

			editedData, err := os.ReadFile(tmpFile.Name())
			if err != nil {
				return fmt.Errorf("failed to read edited file: %w", err)
			}

			if err := storeInst.Insert(name, editedData, true); err != nil {
				return err
			}

			gitCommit(fmt.Sprintf("Edit password for %s.", name))
			return nil
		},
	}

	return cmd
}
