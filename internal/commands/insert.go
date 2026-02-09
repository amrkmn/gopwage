package commands

import (
	"bufio"
	"fmt"
	"github.com/spf13/cobra"
	"os"
	"strings"
)

func NewInsertCmd() *cobra.Command {
	var (
		echoFlag      bool
		multilineFlag bool
		forceFlag     bool
	)

	cmd := &cobra.Command{
		Use:               "insert [name]",
		Short:             "Insert a new password",
		Aliases:           []string{"i"},
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completePasswords,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			if !forceFlag && storeInst.Exists(name) {
				return fmt.Errorf("password %s already exists, use --force to overwrite", name)
			}

			var data string
			if multilineFlag {
				fmt.Println("Enter password (Ctrl+D when done):")
				scanner := bufio.NewScanner(os.Stdin)
				var lines []string
				for scanner.Scan() {
					lines = append(lines, scanner.Text())
				}
				if err := scanner.Err(); err != nil {
					return fmt.Errorf("failed to read input: %w", err)
				}
				data = strings.Join(lines, "\n")
			} else {
				if echoFlag {
					fmt.Print("Enter password: ")
					scanner := bufio.NewScanner(os.Stdin)
					scanner.Scan()
					data = scanner.Text()
				} else {
					password, err := readPassword("Enter password: ")
					if err != nil {
						return err
					}
					data = password

					confirmPassword, err := readPassword("Confirm password: ")
					if err != nil {
						return err
					}
					if password != confirmPassword {
						return fmt.Errorf("passwords do not match")
					}
				}
			}

			if err := storeInst.Insert(name, []byte(data), forceFlag); err != nil {
				return err
			}

			gitCommit(fmt.Sprintf("Add given password for %s to store.", name))
			fmt.Printf("Password %s inserted.\n", name)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&echoFlag, "echo", "e", false, "Echo input")
	cmd.Flags().BoolVarP(&multilineFlag, "multiline", "m", false, "Multi-line entry")
	cmd.Flags().BoolVarP(&forceFlag, "force", "f", false, "Force overwrite")

	return cmd
}
