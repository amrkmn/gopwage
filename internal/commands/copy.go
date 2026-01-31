package commands

import (
	"fmt"
	"github.com/spf13/cobra"
)

func NewCopyCmd() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:               "copy [old] [new]",
		Aliases:           []string{"cp"},
		Short:             "Copy a password",
		Args:              cobra.ExactArgs(2),
		ValidArgsFunction: completeFirstArgPasswords,
		RunE: func(cmd *cobra.Command, args []string) error {
			oldName := args[0]
			newName := args[1]

			if err := storeInst.Copy(oldName, newName, force); err != nil {
				return err
			}

			gitCommit(fmt.Sprintf("Copy password from %s to %s.", oldName, newName))
			return nil
		},
	}

	cmd.Flags().BoolVarP(&force, "force", "f", false, "Force overwrite")

	return cmd
}
