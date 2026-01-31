package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"filippo.io/age"
	"github.com/amrkmn/gopwage/internal/config"
	"github.com/spf13/cobra"
)

func NewInitCmd() *cobra.Command {
	var onlyGit bool

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize passage store with git and generate age key",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.Load()

			if _, err := os.Stat(cfg.IdentitiesFile); os.IsNotExist(err) {
				identity, err := age.GenerateX25519Identity()
				if err != nil {
					return fmt.Errorf("failed to generate age identity: %w", err)
				}

				if err := os.MkdirAll(filepath.Dir(cfg.IdentitiesFile), 0700); err != nil {
					return fmt.Errorf("failed to create identities directory: %w", err)
				}

				var content strings.Builder
				content.WriteString(fmt.Sprintf("# created: %s\n", time.Now().Format(time.RFC3339)))
				content.WriteString(fmt.Sprintf("# public key: %s\n", identity.Recipient()))
				content.WriteString(fmt.Sprintf("%s\n", identity))

				if err := os.WriteFile(cfg.IdentitiesFile, []byte(content.String()), 0600); err != nil {
					return fmt.Errorf("failed to write identities file: %w", err)
				}

				fmt.Printf("Public key: %s\n", identity.Recipient())
				fmt.Println("Generated age identity:", cfg.IdentitiesFile)
			} else if !onlyGit {
				fmt.Println("Age identity already exists:", cfg.IdentitiesFile)
			}

			if err := initComponents(); err != nil {
				return err
			}

			if !isGitRepository(cfg.PassageDir) {
				if err := executeGit(cfg.PassageDir, []string{"init"}); err != nil {
					return fmt.Errorf("failed to initialize git repository: %w", err)
				}
				if err := executeGit(cfg.PassageDir, []string{"config", "diff.age.textconv", "age -d -i " + cfg.IdentitiesFile}); err != nil {
					fmt.Printf("Warning: failed to configure age diff: %v\n", err)
				}
				if err := executeGit(cfg.PassageDir, []string{"add", "."}); err != nil {
					return fmt.Errorf("failed to add files: %w", err)
				}
				if err := executeGit(cfg.PassageDir, []string{"commit", "-m", "Initial commit of password store"}); err != nil {
					return fmt.Errorf("failed to commit: %w", err)
				}
				fmt.Println("Initialized git repository in", cfg.PassageDir)
			} else {
				fmt.Println("Git repository already initialized in", cfg.PassageDir)
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&onlyGit, "git-only", false, "Only initialize git, skip key generation")

	return cmd
}
