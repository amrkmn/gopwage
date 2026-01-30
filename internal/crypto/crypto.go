package crypto

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"filippo.io/age"
	"filippo.io/age/agessh"
	"github.com/amrkmn/passage/internal/config"
)

// Crypto handles age encryption and decryption operations
type Crypto struct {
	config     *config.Config
	identities []age.Identity
	recipients []age.Recipient
}

// New creates a new Crypto instance with loaded identities
func New(cfg *config.Config) (*Crypto, error) {
	c := &Crypto{config: cfg}

	if err := c.loadIdentities(); err != nil {
		return nil, fmt.Errorf("failed to load identities: %w", err)
	}

	return c, nil
}

// loadIdentities loads age identities from the identities file
func (c *Crypto) loadIdentities() error {
	if _, err := os.Stat(c.config.IdentitiesFile); os.IsNotExist(err) {
		return nil // No identities file yet, that's okay for encryption
	}

	file, err := os.Open(c.config.IdentitiesFile)
	if err != nil {
		return fmt.Errorf("failed to open identities file: %w", err)
	}
	defer file.Close()

	identities, err := age.ParseIdentities(file)
	if err != nil {
		return fmt.Errorf("failed to parse identities: %w", err)
	}

	c.identities = identities
	return nil
}

// Encrypt encrypts data using age recipients
func (c *Crypto) Encrypt(data []byte, passPath string) ([]byte, error) {
	recipients, err := c.resolveRecipients(passPath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve recipients: %w", err)
	}

	if len(recipients) == 0 {
		return nil, fmt.Errorf("no recipients found for encryption")
	}

	var buf bytes.Buffer
	w, err := age.Encrypt(&buf, recipients...)
	if err != nil {
		return nil, fmt.Errorf("failed to create age writer: %w", err)
	}

	if _, err := w.Write(data); err != nil {
		return nil, fmt.Errorf("failed to encrypt data: %w", err)
	}

	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("failed to close age writer: %w", err)
	}

	return buf.Bytes(), nil
}

// Decrypt decrypts data using the loaded identities
func (c *Crypto) Decrypt(data []byte) ([]byte, error) {
	if len(c.identities) == 0 {
		return nil, fmt.Errorf("no identities loaded for decryption")
	}

	r, err := age.Decrypt(bytes.NewReader(data), c.identities...)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %w", err)
	}

	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		return nil, fmt.Errorf("failed to read decrypted data: %w", err)
	}

	return buf.Bytes(), nil
}

// EncryptToFile encrypts data and writes to a file
func (c *Crypto) EncryptToFile(data []byte, passPath, outputPath string) error {
	encrypted, err := c.Encrypt(data, passPath)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0700); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(outputPath, encrypted, 0600); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// DecryptFromFile reads and decrypts a file
func (c *Crypto) DecryptFromFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	return c.Decrypt(data)
}

// resolveRecipients finds the appropriate recipients for a password path
func (c *Crypto) resolveRecipients(passPath string) ([]age.Recipient, error) {
	// 1. Check environment variable override for recipients file
	if c.config.RecipientsFile != "" {
		return c.parseRecipientsFile(c.config.RecipientsFile)
	}

	// 2. Check environment variable for space-separated recipients
	if c.config.Recipients != "" {
		return c.parseRecipientsString(c.config.Recipients)
	}

	// 3. Search for .age-recipients file in directory hierarchy
	recipientsFile := c.findRecipientsFile(passPath)
	if recipientsFile != "" {
		return c.parseRecipientsFile(recipientsFile)
	}

	// 4. Fall back to deriving recipients from loaded identities
	if len(c.identities) > 0 {
		recipients, err := c.identitiesToRecipients()
		if err != nil {
			return nil, fmt.Errorf("failed to derive recipients from identities: %w", err)
		}
		if len(recipients) > 0 {
			return recipients, nil
		}
	}

	return nil, fmt.Errorf("no recipients configured")
}

// identitiesToRecipients converts loaded X25519 identities to recipients
func (c *Crypto) identitiesToRecipients() ([]age.Recipient, error) {
	var recipients []age.Recipient
	
	for _, identity := range c.identities {
		// Try to convert X25519 identity to recipient
		if x25519Identity, ok := identity.(*age.X25519Identity); ok {
			recipients = append(recipients, x25519Identity.Recipient())
		}
	}
	
	return recipients, nil
}

// findRecipientsFile searches up the directory tree for .age-recipients files
func (c *Crypto) findRecipientsFile(passPath string) string {
	dir := filepath.Join(c.config.PassageDir, filepath.Dir(passPath))

	for {
		recipientsFile := filepath.Join(dir, ".age-recipients")
		if _, err := os.Stat(recipientsFile); err == nil {
			return recipientsFile
		}

		parent := filepath.Dir(dir)
		if parent == dir || !strings.HasPrefix(dir, c.config.PassageDir) {
			break
		}
		dir = parent
	}

	return ""
}

// parseRecipientsFile parses recipients from a file
func (c *Crypto) parseRecipientsFile(path string) ([]age.Recipient, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open recipients file: %w", err)
	}
	defer file.Close()

	var recipients []age.Recipient
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		recipient, err := parseRecipient(line)
		if err != nil {
			continue // Skip invalid recipients
		}
		recipients = append(recipients, recipient)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read recipients file: %w", err)
	}

	return recipients, nil
}

// parseRecipientsString parses space-separated recipients
func (c *Crypto) parseRecipientsString(recipientsStr string) ([]age.Recipient, error) {
	var recipients []age.Recipient

	for _, line := range strings.Fields(recipientsStr) {
		recipient, err := parseRecipient(line)
		if err != nil {
			continue
		}
		recipients = append(recipients, recipient)
	}

	return recipients, nil
}

// parseRecipient parses a single recipient string
func parseRecipient(s string) (age.Recipient, error) {
	// Try as age native recipient (X25519 public key)
	if r, err := age.ParseX25519Recipient(s); err == nil {
		return r, nil
	}

	// Try as SSH recipient
	if r, err := agessh.ParseRecipient(s); err == nil {
		return r, nil
	}

	return nil, fmt.Errorf("unknown recipient format: %s", s)
}
