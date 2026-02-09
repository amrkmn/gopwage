package commands

import (
	"fmt"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"strings"
)

func NewGenerateCmd() *cobra.Command {
	var (
		noSymbols bool
		clipFlag  bool
		inPlace   bool
		forceFlag bool
		length    int
	)

	cmd := &cobra.Command{
		Use:               "generate [name]",
		Short:             "Generate a random password",
		Aliases:           []string{"g"},
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completePasswords,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			if length == 0 {
				length = cfg.GeneratedLength
			}

			password := generatePassword(length, !noSymbols)

			if inPlace && storeInst.Exists(name) {
				data, err := storeInst.Show(name)
				if err != nil {
					return err
				}
				lines := strings.Split(string(data), "\n")
				lines[0] = password
				password = strings.Join(lines, "\n")
			}

			if err := storeInst.Insert(name, []byte(password), forceFlag || inPlace); err != nil {
				return err
			}

			if inPlace {
				gitCommit(fmt.Sprintf("Replace generated password for %s.", name))
			} else {
				gitCommit(fmt.Sprintf("Add generated password for %s.", name))
			}

			if clipFlag {
				return clipInst.Copy(password)
			}

			bold := color.New(color.Bold)
			yellow := color.New(color.Bold, color.FgYellow)

			bold.Printf("The generated password for ")
			bold.Printf("%s", name)
			bold.Printf(" is:\n")
			yellow.Println(password)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&noSymbols, "no-symbols", "n", false, "Use alphanumeric only")
	cmd.Flags().BoolVarP(&clipFlag, "clip", "c", false, "Copy to clipboard")
	cmd.Flags().BoolVarP(&inPlace, "in-place", "i", false, "Replace only first line")
	cmd.Flags().BoolVarP(&forceFlag, "force", "f", false, "Force overwrite")
	cmd.Flags().IntVarP(&length, "length", "l", 0, "Password length")

	return cmd
}
