package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/amrkmn/passage/internal/config"
	"github.com/amrkmn/passage/internal/crypto"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// Store represents the password store
type Store struct {
	config *config.Config
	crypto *crypto.Crypto
	repo   *git.Repository
}

// New creates a new Store instance
func New(cfg *config.Config, crypto *crypto.Crypto) (*Store, error) {
	s := &Store{
		config: cfg,
		crypto: crypto,
	}

	// Ensure store directory exists
	if err := os.MkdirAll(cfg.PassageDir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create store directory: %w", err)
	}

	// Try to open git repository if it exists
	repo, err := git.PlainOpen(cfg.PassageDir)
	if err == nil {
		s.repo = repo
	}

	return s, nil
}

// InitGit initializes a git repository in the store
func (s *Store) InitGit() error {
	repo, err := git.PlainInit(s.config.PassageDir, false)
	if err != nil {
		return fmt.Errorf("failed to initialize git repository: %w", err)
	}

	s.repo = repo

	// Configure git to handle .age files
	config, err := repo.Config()
	if err != nil {
		return fmt.Errorf("failed to get git config: %w", err)
	}

	config.Raw.Section("diff").Subsection("age").SetOption("binary", "true")
	// Note: textconv requires shell script, we'll skip it for now
	// Could be configured manually if needed

	if err := repo.SetConfig(config); err != nil {
		return fmt.Errorf("failed to set git config: %w", err)
	}

	return nil
}

// HasGit returns true if the store is a git repository
func (s *Store) HasGit() bool {
	return s.repo != nil
}

// GetPasswordPath returns the full file path for a password entry
func (s *Store) GetPasswordPath(name string) string {
	// Clean the path to prevent directory traversal
	name = filepath.Clean(name)
	name = strings.TrimPrefix(name, "/")
	name = strings.TrimPrefix(name, ".")

	return filepath.Join(s.config.PassageDir, name+".age")
}

// List returns all password entries in the store
func (s *Store) List(prefix string) ([]string, error) {
	var passwords []string

	searchPath := s.config.PassageDir
	if prefix != "" {
		searchPath = filepath.Join(s.config.PassageDir, prefix)
	}

	err := filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && strings.HasSuffix(path, ".age") {
			// Get relative path from store root
			relPath, err := filepath.Rel(s.config.PassageDir, path)
			if err != nil {
				return err
			}

			// Remove .age extension
			relPath = strings.TrimSuffix(relPath, ".age")
			passwords = append(passwords, relPath)
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to list passwords: %w", err)
	}

	return passwords, nil
}

// Exists checks if a password entry exists
func (s *Store) Exists(name string) bool {
	path := s.GetPasswordPath(name)
	_, err := os.Stat(path)
	return err == nil
}

// Insert adds a new password to the store
func (s *Store) Insert(name string, data []byte, force bool) error {
	passPath := s.GetPasswordPath(name)

	if !force && s.Exists(name) {
		return fmt.Errorf("password %s already exists, use --force to overwrite", name)
	}

	if err := os.MkdirAll(filepath.Dir(passPath), 0700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := s.crypto.EncryptToFile(data, name, passPath); err != nil {
		return fmt.Errorf("failed to encrypt password: %w", err)
	}

	return s.gitCommit(name, fmt.Sprintf("Add %s", name))
}

// Show retrieves and decrypts a password
func (s *Store) Show(name string) ([]byte, error) {
	if !s.Exists(name) {
		return nil, fmt.Errorf("password %s not found", name)
	}

	passPath := s.GetPasswordPath(name)
	return s.crypto.DecryptFromFile(passPath)
}

// Remove deletes a password from the store
func (s *Store) Remove(name string, recursive bool) error {
	passPath := s.GetPasswordPath(name)

	info, err := os.Stat(passPath)
	if err != nil {
		// Try as directory
		dirPath := filepath.Join(s.config.PassageDir, name)
		info, err = os.Stat(dirPath)
		if err != nil {
			return fmt.Errorf("password %s not found", name)
		}
		passPath = dirPath
	}

	if info.IsDir() && !recursive {
		return fmt.Errorf("%s is a directory, use --recursive to delete", name)
	}

	if err := os.RemoveAll(passPath); err != nil {
		return fmt.Errorf("failed to remove password: %w", err)
	}

	return s.gitCommit(name, fmt.Sprintf("Remove %s", name))
}

// Move renames/moves a password
func (s *Store) Move(oldName, newName string, force bool) error {
	if !force && s.Exists(newName) {
		return fmt.Errorf("password %s already exists, use --force to overwrite", newName)
	}

	// Decrypt old password
	data, err := s.Show(oldName)
	if err != nil {
		return err
	}

	// Re-encrypt at new location (may have different recipients)
	if err := s.Insert(newName, data, force); err != nil {
		return err
	}

	// Remove old password
	if err := s.Remove(oldName, false); err != nil {
		return err
	}

	return s.gitCommit(newName, fmt.Sprintf("Rename %s to %s", oldName, newName))
}

// Copy copies a password
func (s *Store) Copy(oldName, newName string, force bool) error {
	if !force && s.Exists(newName) {
		return fmt.Errorf("password %s already exists, use --force to overwrite", newName)
	}

	// Decrypt old password
	data, err := s.Show(oldName)
	if err != nil {
		return err
	}

	// Re-encrypt at new location (may have different recipients)
	return s.Insert(newName, data, force)
}

// gitCommit commits changes to git if repository exists
func (s *Store) gitCommit(name, message string) error {
	if s.repo == nil {
		return nil // No git repository, skip
	}

	worktree, err := s.repo.Worktree()
	if err != nil {
		return fmt.Errorf("failed to get worktree: %w", err)
	}

	// Stage the file
	_, err = worktree.Add(name + ".age")
	if err != nil {
		// Try adding the directory or file
		passPath := s.GetPasswordPath(name)
		relPath, _ := filepath.Rel(s.config.PassageDir, passPath)
		_, err = worktree.Add(relPath)
		if err != nil {
			return fmt.Errorf("failed to stage changes: %w", err)
		}
	}

	// Commit
	_, err = worktree.Commit(message, &git.CommitOptions{
		Author: &object.Signature{
			Name:  "Passage",
			Email: "passage@local",
			When:  time.Now(),
		},
	})

	if err != nil {
		return fmt.Errorf("failed to commit: %w", err)
	}

	return nil
}
