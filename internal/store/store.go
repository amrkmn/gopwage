package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/amrkmn/gopwage/internal/config"
	"github.com/amrkmn/gopwage/internal/crypto"
)

// Store represents a password store
type Store struct {
	config *config.Config
	crypto *crypto.Crypto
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

	return s, nil
}

// GetPasswordPath returns the full file path for a password entry
func (s *Store) GetPasswordPath(name string) string {
	// Clean path to prevent directory traversal
	name = filepath.Clean(name)
	name = strings.TrimPrefix(name, "/")
	name = strings.TrimPrefix(name, ".")

	return filepath.Join(s.config.PassageDir, name+".age")
}

// List returns all password entries in store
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

// Insert adds a new password to store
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

	return nil
}

// Show retrieves and decrypts a password
func (s *Store) Show(name string) ([]byte, error) {
	if !s.Exists(name) {
		return nil, fmt.Errorf("password %s not found", name)
	}

	passPath := s.GetPasswordPath(name)
	return s.crypto.DecryptFromFile(passPath)
}

// Remove deletes a password from store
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

	return nil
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

	return nil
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
