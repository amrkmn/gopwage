package commands

import (
	"fmt"
	"github.com/spf13/cobra"
)

func NewRemoveCmd() *cobra.Command {
	var (
		recursive bool
		force     bool
	)

	cmd := &cobra.Command{
		Use:               "remove [name]",
		Aliases:           []string{"rm", "delete"},
		Short:             "Remove a password",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completePasswords,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			if err := storeInst.Remove(name, recursive); err != nil {
				return err
			}

			gitCommit(fmt.Sprintf("Remove password for %s.", name))
			fmt.Printf("Password %s removed.\n", name)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&recursive, "recursive", "r", false, "Recursive delete")
	cmd.Flags().BoolVarP(&force, "force", "f", false, "Force without confirmation")

	return cmd
}
