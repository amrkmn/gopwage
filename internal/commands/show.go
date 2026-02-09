package commands

import (
	"fmt"
	"github.com/spf13/cobra"
	"strings"
)

func NewShowCmd() *cobra.Command {
	var (
		clipFlag   bool
		lineNumber int
	)

	cmd := &cobra.Command{
		Use:     "show [name]",
		Short:   "Show a password",
		Aliases: []string{"s"},
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			data, err := storeInst.Show(name)
			if err != nil {
				return err
			}

			lines := strings.Split(string(data), "\n")

			if lineNumber < 1 {
				lineNumber = 1
			}

			var output string
			if lineNumber <= len(lines) {
				output = lines[lineNumber-1]
			} else {
				return fmt.Errorf("line %d does not exist in password", lineNumber)
			}

			if clipFlag {
				return clipInst.Copy(output)
			}

			fmt.Print(string(data))
			if !strings.HasSuffix(string(data), "\n") {
				fmt.Println()
			}
			return nil
		},
	}

	cmd.Flags().BoolVarP(&clipFlag, "clip", "c", false, "Copy to clipboard")
	cmd.Flags().IntVarP(&lineNumber, "line", "l", 1, "Line number to copy/show")

	return cmd
}
