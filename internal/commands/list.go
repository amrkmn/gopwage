package commands

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
)

func NewListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list [prefix]",
		Aliases: []string{"ls"},
		Short:   "List passwords",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			prefix := ""
			if len(args) > 0 {
				prefix = args[0]
			}

			passwords, err := storeInst.List(prefix)
			if err != nil {
				return err
			}

			if len(passwords) == 0 {
				fmt.Println("Password store is empty.")
				return nil
			}

			sort.Strings(passwords)
			tree := buildTree(passwords)
			printTree(tree, "", false)
			return nil
		},
	}

	return cmd
}
