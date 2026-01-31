package commands

import (
	"fmt"
	"github.com/spf13/cobra"
	"strings"
)

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "gopwage [name]",
		Short: "A password manager using age encryption",
		Long: `gopwage is a password manager that uses age encryption instead of GnuPG.
It stores passwords in an encrypted directory and supports git integration.`,
		Args: cobra.ArbitraryArgs,
		// No ValidArgsFunction at root - only show subcommands
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return initComponents()
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				name := args[0]
				data, err := storeInst.Show(name)
				if err != nil {
					return err
				}

				fmt.Print(string(data))
				if !strings.HasSuffix(string(data), "\n") {
					fmt.Println()
				}
				return nil
			}

			passwords, err := storeInst.List("")
			if err != nil {
				return err
			}

			if len(passwords) == 0 {
				fmt.Println("Password store is empty.")
				return nil
			}

			tree := buildTree(passwords)
			printTree(tree, "", true)
			return nil
		},
	}

	rootCmd.AddCommand(NewShowCmd())
	rootCmd.AddCommand(NewInsertCmd())
	rootCmd.AddCommand(NewEditCmd())
	rootCmd.AddCommand(NewGenerateCmd())
	rootCmd.AddCommand(NewListCmd())
	rootCmd.AddCommand(NewRemoveCmd())
	rootCmd.AddCommand(NewMoveCmd())
	rootCmd.AddCommand(NewCopyCmd())
	rootCmd.AddCommand(NewGitCmd())
	rootCmd.AddCommand(NewInitCmd())
	rootCmd.AddCommand(NewVersionCmd())
	rootCmd.AddCommand(NewCompletionCmd())

	return rootCmd
}
