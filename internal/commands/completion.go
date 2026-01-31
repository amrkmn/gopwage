package commands

import (
	"github.com/spf13/cobra"
)

func NewCompletionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "Generate shell completion script",
		Long: `Generate shell completion script for gopwage.

To load completions:

Bash:
  $ source <(gopwage completion bash)
  # To load completions for each session, execute once:
  # Linux: gopwage completion bash > /etc/bash_completion.d/gopwage
  # macOS: gopwage completion bash > $(brew --prefix)/etc/bash_completion.d/gopwage

Zsh:
  $ source <(gopwage completion zsh)
  # To load completions for each session, execute once:
  # $ gopwage completion zsh > "${fpath[1]}/_gopwage"

Fish:
  $ gopwage completion fish | source
  # To load completions for each session, execute once:
  # $ gopwage completion fish > ~/.config/fish/completions/gopwage.fish

PowerShell:
  $ gopwage completion powershell | Out-String | Invoke-Expression
  # To load completions for every new session, run:
  # $ gopwage completion powershell > gopwage.ps1
  # and source it from your PowerShell profile.
`,
		DisableFlagsInUseLine: true,
		ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
		Args:                  cobra.ExactValidArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			switch args[0] {
			case "bash":
				cmd.Root().GenBashCompletion(cmd.OutOrStdout())
			case "zsh":
				// Use standard Cobra zsh completion like rclone does
				cmd.Root().GenZshCompletion(cmd.OutOrStdout())
			case "fish":
				cmd.Root().GenFishCompletion(cmd.OutOrStdout(), true)
			case "powershell":
				cmd.Root().GenPowerShellCompletion(cmd.OutOrStdout())
			}
		},
	}

	return cmd
}
