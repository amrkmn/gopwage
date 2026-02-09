package commands

import (
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "pwage [command] [flags]",
		Short: "A password manager using age encryption instead of GnuPG.",
		Long: `pwage is a password manager that uses age encryption instead of GnuPG.
It stores passwords in an encrypted directory and supports git integration.`,
		Args: cobra.NoArgs,
		// No ValidArgsFunction at root - only show subcommands
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return initComponents()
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
