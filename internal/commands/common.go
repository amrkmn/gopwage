package commands

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"syscall"

	"github.com/amrkmn/pwage/internal/clipboard"
	"github.com/amrkmn/pwage/internal/config"
	"github.com/amrkmn/pwage/internal/crypto"
	"github.com/amrkmn/pwage/internal/store"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// Make a debug message while doing the completion.
//
// These end up in the file specified by BASH_COMP_DEBUG_FILE
func compLogf(format string, a ...any) {
	cobra.CompDebugln(fmt.Sprintf(format, a...), true)
}

var (
	storeInst  *store.Store
	clipInst   *clipboard.Clipboard
	cryptoInst *crypto.Crypto
	cfg        *config.Config
	cyan       = color.New(color.FgCyan)
	blue       = color.New(color.FgBlue)
)

func initComponents() error {
	var err error
	cfg = config.Load()
	cryptoInst, err = crypto.New(cfg)
	if err != nil {
		return err
	}
	storeInst, err = store.New(cfg, cryptoInst)
	if err != nil {
		return err
	}
	clipInst = clipboard.New(cfg)
	return nil
}

// Add passwords to the completions being built up
func addPasswords(toComplete string, completions []string) []string {
	if err := initComponents(); err != nil {
		compLogf("Failed to init components: %v", err)
		return completions
	}

	passwords, err := storeInst.List("")
	if err != nil {
		compLogf("Failed to list passwords: %v", err)
		return completions
	}

	for _, password := range passwords {
		if strings.HasPrefix(password, toComplete) {
			// Add empty description with just tab - this ensures zsh treats them uniformly
			completions = append(completions, password+"\t")
		}
	}
	return completions
}

func completePasswords(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	compLogf("ValidArgsFunction called with args=%q toComplete=%q", args, toComplete)

	completions := []string{}
	completions = addPasswords(toComplete, completions)

	compLogf("completePasswords returning ShellCompDirectiveDefault")
	return completions, cobra.ShellCompDirectiveDefault
}

func completeFirstArgPasswords(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	// Only complete passwords
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveDefault
	}
	return completePasswords(cmd, args, toComplete)
}

type treeNode struct {
	name     string
	children map[string]*treeNode
}

func buildTree(passwords []string) *treeNode {
	root := &treeNode{name: "", children: make(map[string]*treeNode)}
	for _, password := range passwords {
		parts := strings.Split(password, "/")
		current := root
		for _, part := range parts {
			if _, ok := current.children[part]; !ok {
				current.children[part] = &treeNode{name: part, children: make(map[string]*treeNode)}
			}
			current = current.children[part]
		}
	}
	return root
}

func printTree(node *treeNode, prefix string, isLast bool) {
	if node.name == "" {
		keys := make([]string, 0, len(node.children))
		for k := range node.children {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for i, k := range keys {
			isLastChild := i == len(keys)-1
			printTree(node.children[k], prefix, isLastChild)
		}
		return
	}

	isDir := len(node.children) > 0

	connector := "├── "
	if !isLast {
		if isDir {
			cyan.Printf("%s%s%s\n", prefix, connector, node.name)
		} else {
			blue.Printf("%s%s%s\n", prefix, connector, node.name)
		}
		prefix += "│   "
	} else {
		if isDir {
			cyan.Printf("%s%s%s\n", prefix, "└── ", node.name)
		} else {
			blue.Printf("%s%s%s\n", prefix, "└── ", node.name)
		}
		prefix += "    "
	}

	keys := make([]string, 0, len(node.children))
	for k := range node.children {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for i, k := range keys {
		isLastChild := i == len(keys)-1
		printTree(node.children[k], prefix, isLastChild)
	}
}

func generatePassword(length int, useSymbols bool) string {
	letters := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits := "0123456789"
	symbols := "!@#$%^&*()_+-=[]{}|;:,.<>?"

	charset := letters + digits
	if useSymbols {
		charset += symbols
	}

	password := make([]byte, length)
	for i := range length {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		password[i] = charset[n.Int64()]
	}

	return string(password)
}

func readPassword(prompt string) (string, error) {
	fmt.Print(prompt)
	password, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return "", err
	}
	return string(password), nil
}
