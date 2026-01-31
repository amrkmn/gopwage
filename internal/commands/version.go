package commands

import (
	"fmt"
	"github.com/spf13/cobra"
	"runtime"
)

func NewVersionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Show version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("gopwage v%s built with %s\n", "1.7.4", runtime.Version())
		},
	}

	return cmd
}
