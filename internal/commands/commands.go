package commands

import (
	"bufio"
	"crypto/rand"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"filippo.io/age"
	"github.com/amrkmn/passage/internal/clipboard"
	"github.com/amrkmn/passage/internal/config"
	"github.com/amrkmn/passage/internal/crypto"
	"github.com/amrkmn/passage/internal/qrcode"
	"github.com/amrkmn/passage/internal/store"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var (
	cfg        *config.Config
	cryptoInst *crypto.Crypto
	storeInst  *store.Store
	clipInst   *clipboard.Clipboard
)

// NewRootCmd creates the root command
func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "passage [name]",
		Short: "A password manager using age encryption",
		Long: `Passage is a password manager that uses age encryption instead of GnuPG.
It stores passwords in an encrypted directory and supports git integration.`,
		Args: cobra.ArbitraryArgs,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return initComponents()
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			// If password name provided, show it (like passage [name])
			if len(args) > 0 {
				name := args[0]
				data, err := storeInst.Show(name)
				if err != nil {
					return err
				}

				// Print the password
				fmt.Print(string(data))
				if !strings.HasSuffix(string(data), "\n") {
					fmt.Println()
				}
				return nil
			}

			// If no subcommand specified, list passwords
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

	// Add subcommands
	rootCmd.AddCommand(newShowCmd())
	rootCmd.AddCommand(newInsertCmd())
	rootCmd.AddCommand(newGenerateCmd())
	rootCmd.AddCommand(newListCmd())
	rootCmd.AddCommand(newRemoveCmd())
	rootCmd.AddCommand(newMoveCmd())
	rootCmd.AddCommand(newCopyCmd())
	rootCmd.AddCommand(newShowCmd())
	rootCmd.AddCommand(newInsertCmd())
	rootCmd.AddCommand(newGenerateCmd())
	rootCmd.AddCommand(newListCmd())
	rootCmd.AddCommand(newRemoveCmd())
	rootCmd.AddCommand(newMoveCmd())
	rootCmd.AddCommand(newCopyCmd())
	rootCmd.AddCommand(newEditCmd())
	rootCmd.AddCommand(newGitCmd())
	rootCmd.AddCommand(newInitCmd())
	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newCompletionCmd())

	return rootCmd
}

// initComponents initializes the shared components
func initComponents() error {
	cfg = config.Load()

	var err error
	cryptoInst, err = crypto.New(cfg)
	if err != nil {
		return fmt.Errorf("failed to initialize crypto: %w", err)
	}

	storeInst, err = store.New(cfg, cryptoInst)
	if err != nil {
		return fmt.Errorf("failed to initialize store: %w", err)
	}

	clipInst = clipboard.New(cfg)
	return nil
}

// newShowCmd creates the show command
func newShowCmd() *cobra.Command {
	var (
		clipFlag   bool
		qrFlag     bool
		lineNumber int
	)

	cmd := &cobra.Command{
		Use:   "show [name]",
		Short: "Show a password",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			data, err := storeInst.Show(name)
			if err != nil {
				return err
			}

			lines := strings.Split(string(data), "\n")

			// Get the line to display
			if lineNumber < 1 {
				lineNumber = 1
			}

			var output string
			if lineNumber <= len(lines) {
				output = lines[lineNumber-1]
			} else {
				return fmt.Errorf("line %d does not exist in password", lineNumber)
			}

			if clipFlag {
				return clipInst.Copy(output)
			}

			if qrFlag {
				return qrcode.Display(output)
			}

			// Print the password
			fmt.Print(string(data))
			if !strings.HasSuffix(string(data), "\n") {
				fmt.Println()
			}
			return nil
		},
	}

	cmd.Flags().BoolVarP(&clipFlag, "clip", "c", false, "Copy to clipboard")
	cmd.Flags().BoolVarP(&qrFlag, "qrcode", "q", false, "Show as QR code")
	cmd.Flags().IntVarP(&lineNumber, "line", "l", 1, "Line number to copy/show")

	return cmd
}

// readPassword reads a password from terminal with cross-platform support
func readPassword(prompt string) (string, error) {
	fmt.Print(prompt)

	// Try standard terminal read first
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	if err == nil {
		fmt.Println()
		return string(password), nil
	}

	// On Windows, try opening the console directly
	if runtime.GOOS == "windows" {
		con, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
		if err == nil {
			defer con.Close()
			password, err = term.ReadPassword(int(con.Fd()))
			if err == nil {
				fmt.Println()
				return string(password), nil
			}
		}
	}

	return "", fmt.Errorf("failed to read password: %w", err)
}

// newInsertCmd creates the insert command
func newInsertCmd() *cobra.Command {
	var (
		echoFlag      bool
		multilineFlag bool
		forceFlag     bool
	)

	cmd := &cobra.Command{
		Use:   "insert [name]",
		Short: "Insert a new password",
		Args:  cobra.ExactArgs(1),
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
					// Read password without echo using terminal
					password, err := readPassword("Enter password: ")
					if err != nil {
						return err
					}
					data = password

					// Confirm password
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

			fmt.Printf("Password %s inserted.\n", name)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&echoFlag, "echo", "e", false, "Echo input")
	cmd.Flags().BoolVarP(&multilineFlag, "multiline", "m", false, "Multi-line entry")
	cmd.Flags().BoolVarP(&forceFlag, "force", "f", false, "Force overwrite")

	return cmd
}

// newEditCmd creates the edit command
func newEditCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "edit [name]",
		Short: "Edit a password with $EDITOR",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			// Decrypt password
			data, err := storeInst.Show(name)
			if err != nil {
				return err
			}

			// Get editor from environment or default
			editor := os.Getenv("EDITOR")
			if editor == "" {
				// Try common editors
				editors := []string{"nvim", "vim", "vi", "nano", "notepad", "code"}
				for _, e := range editors {
					if path, err := exec.LookPath(e); err == nil {
						editor = path
						break
					}
				}
				if editor == "" {
					editor = "vi" // Fallback
				}
			}

			// Create temp file
			tmpFile, err := os.CreateTemp("", "passage-edit-*")
			if err != nil {
				return fmt.Errorf("failed to create temp file: %w", err)
			}
			defer os.Remove(tmpFile.Name())

			// Write password to temp file
			if _, err := tmpFile.Write(data); err != nil {
				return fmt.Errorf("failed to write temp file: %w", err)
			}
			tmpFile.Close()

			// Open editor
			editCmd := exec.Command(editor, tmpFile.Name())
			editCmd.Stdin = os.Stdin
			editCmd.Stdout = os.Stdout
			editCmd.Stderr = os.Stderr

			if err := editCmd.Run(); err != nil {
				return fmt.Errorf("editor failed: %w", err)
			}

			// Read back the edited content
			editedData, err := os.ReadFile(tmpFile.Name())
			if err != nil {
				return fmt.Errorf("failed to read edited file: %w", err)
			}

			// Re-encrypt and save
			return storeInst.Insert(name, editedData, true)
		},
	}

	return cmd
}

// newGenerateCmd creates the generate command
func newGenerateCmd() *cobra.Command {
	var (
		noSymbols bool
		clipFlag  bool
		inPlace   bool
		forceFlag bool
		length    int
	)

	cmd := &cobra.Command{
		Use:   "generate [name]",
		Short: "Generate a random password",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			if length == 0 {
				length = cfg.GeneratedLength
			}

			password := generatePassword(length, !noSymbols)

			if inPlace && storeInst.Exists(name) {
				// Read existing, replace first line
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

			if clipFlag {
				return clipInst.Copy(password)
			}

			// Match original passage output format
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

// TreeNode represents a node in the password tree
type TreeNode struct {
	name     string
	children map[string]*TreeNode
	isFile   bool
}

// newListCmd creates the list command
func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "ls [prefix]",
		Aliases: []string{"list"},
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

			// Build tree structure like original passage
			tree := buildTree(passwords)
			printTree(tree, "", true)
			return nil
		},
	}

	return cmd
}

// buildTree builds a tree structure from password paths
func buildTree(passwords []string) *TreeNode {
	root := &TreeNode{name: "Passage", children: make(map[string]*TreeNode)}

	for _, pass := range passwords {
		parts := strings.Split(pass, "/")
		current := root

		for i, part := range parts {
			if _, exists := current.children[part]; !exists {
				current.children[part] = &TreeNode{
					name:     part,
					children: make(map[string]*TreeNode),
					isFile:   i == len(parts)-1,
				}
			}
			current = current.children[part]
		}
	}

	return root
}

// printTree prints the tree structure with proper formatting
func printTree(node *TreeNode, prefix string, isRoot bool) {
	if isRoot {
		// Print root name "Passage" in blue bold
		rootName := color.New(color.Bold, color.FgBlue).Sprint(node.name)
		fmt.Println(rootName)
	}

	// Sort children for consistent output
	var names []string
	for name := range node.children {
		names = append(names, name)
	}
	sort.Strings(names)

	for i, name := range names {
		child := node.children[name]
		isLast := i == len(names)-1

		// Build the display name
		var displayName string
		if child.isFile {
			displayName = child.name
		} else {
			// Directories in blue bold
			displayName = color.New(color.Bold, color.FgBlue).Sprint(child.name)
		}

		// Print the current node
		if isLast {
			fmt.Println(prefix + "└── " + displayName)
		} else {
			fmt.Println(prefix + "├── " + displayName)
		}

		// Build prefix for children
		var childPrefix string
		if isLast {
			childPrefix = prefix + "    "
		} else {
			childPrefix = prefix + "│   "
		}

		// Recursively print children
		printTreeChildren(child, childPrefix)
	}
}

// printTreeChildren recursively prints children nodes
func printTreeChildren(node *TreeNode, prefix string) {
	// Sort children for consistent output
	var names []string
	for name := range node.children {
		names = append(names, name)
	}
	sort.Strings(names)

	for i, name := range names {
		child := node.children[name]
		isLast := i == len(names)-1

		// Build the display name
		var displayName string
		if child.isFile {
			displayName = child.name
		} else {
			// Directories in blue bold
			displayName = color.New(color.Bold, color.FgBlue).Sprint(child.name)
		}

		// Print the current node
		if isLast {
			fmt.Println(prefix + "└── " + displayName)
		} else {
			fmt.Println(prefix + "├── " + displayName)
		}

		// Build prefix for children
		var childPrefix string
		if isLast {
			childPrefix = prefix + "    "
		} else {
			childPrefix = prefix + "│   "
		}

		// Recursively print children
		printTreeChildren(child, childPrefix)
	}
}

// newRemoveCmd creates the remove command
func newRemoveCmd() *cobra.Command {
	var (
		recursive bool
		force     bool
	)

	cmd := &cobra.Command{
		Use:     "rm [name]",
		Aliases: []string{"remove", "delete"},
		Short:   "Remove a password",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			if !force {
				fmt.Printf("Are you sure you would like to delete %s? [y/N] ", name)
				var response string
				fmt.Scanln(&response)
				if strings.ToLower(response) != "y" {
					return nil
				}
			}

			if err := storeInst.Remove(name, recursive); err != nil {
				return err
			}

			fmt.Printf("%s removed\n", name)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&recursive, "recursive", "r", false, "Recursive delete")
	cmd.Flags().BoolVarP(&force, "force", "f", false, "Force without confirmation")

	return cmd
}

// newMoveCmd creates the move command
func newMoveCmd() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:     "mv [old] [new]",
		Aliases: []string{"rename"},
		Short:   "Move/rename a password",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			oldName := args[0]
			newName := args[1]

			return storeInst.Move(oldName, newName, force)
		},
	}

	cmd.Flags().BoolVarP(&force, "force", "f", false, "Force overwrite")

	return cmd
}

// newCopyCmd creates the copy command
func newCopyCmd() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:     "cp [old] [new]",
		Aliases: []string{"copy"},
		Short:   "Copy a password",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			oldName := args[0]
			newName := args[1]

			return storeInst.Copy(oldName, newName, force)
		},
	}

	cmd.Flags().BoolVarP(&force, "force", "f", false, "Force overwrite")

	return cmd
}

// newGitCmd creates the git command (passthrough)
func newGitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:                "git [args...]",
		Short:              "Execute git commands on the password store",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return executeGit(cfg.PassageDir, args)
		},
	}

	return cmd
}

// newInitCmd creates the init command
func newInitCmd() *cobra.Command {
	var onlyGit bool

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize passage store with git and generate age key",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Generate age key if it doesn't exist
			if _, err := os.Stat(cfg.IdentitiesFile); os.IsNotExist(err) {
				identity, err := age.GenerateX25519Identity()
				if err != nil {
					return fmt.Errorf("failed to generate age identity: %w", err)
				}

				// Create the .passage directory if needed
				if err := os.MkdirAll(filepath.Dir(cfg.IdentitiesFile), 0700); err != nil {
					return fmt.Errorf("failed to create identities directory: %w", err)
				}

				// Write the identity file with comments (matching age-keygen format)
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

			// Initialize git if not already initialized
			if !storeInst.HasGit() {
				if err := storeInst.InitGit(); err != nil {
					return err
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

// newVersionCmd creates the version command
func newVersionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Show version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("passage v%s built with %s\n", "1.7.4", runtime.Version())
		},
	}

	return cmd
}

// newCompletionCmd creates the completion command
func newCompletionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "Generate shell completion script",
		Long: `Generate shell completion script for passage.

To load completions:

Bash:
  $ source <(passage completion bash)
  # To load completions for each session, execute once:
  # Linux: passage completion bash > /etc/bash_completion.d/passage
  # macOS: passage completion bash > $(brew --prefix)/etc/bash_completion.d/passage

Zsh:
  $ source <(passage completion zsh)
  # To load completions for each session, execute once:
  $ passage completion zsh > "${fpath[1]}/_passage"

Fish:
  $ passage completion fish | source
  # To load completions for each session, execute once:
  $ passage completion fish > ~/.config/fish/completions/passage.fish

PowerShell:
  $ passage completion powershell | Out-String | Invoke-Expression
  # To load completions for every new session, run:
  $ passage completion powershell > passage.ps1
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

// generatePassword generates a cryptographically secure random password
func generatePassword(length int, useSymbols bool) string {
	const (
		alphanumeric = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
		symbols      = "!@#$%^&*()_+-=[]{}|;:,.<>?"
	)

	charset := alphanumeric
	if useSymbols {
		charset += symbols
	}

	// Cryptographically secure random generation using crypto/rand
	password := make([]byte, length)
	charsetLen := big.NewInt(int64(len(charset)))

	for i := range password {
		idx, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			// Fallback to simpler method if crypto/rand fails
			password[i] = charset[i%len(charset)]
		} else {
			password[i] = charset[idx.Int64()]
		}
	}

	return string(password)
}
