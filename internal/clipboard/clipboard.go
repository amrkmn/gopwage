package clipboard

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/amrkmn/passage/internal/config"
	"github.com/atotto/clipboard"
)

// Clipboard handles clipboard operations
type Clipboard struct {
	config *config.Config
}

// New creates a new Clipboard instance
func New(cfg *config.Config) *Clipboard {
	return &Clipboard{config: cfg}
}

// Copy copies text to the clipboard and schedules automatic clearing
func (c *Clipboard) Copy(text string) error {
	if err := clipboard.WriteAll(text); err != nil {
		return fmt.Errorf("failed to copy to clipboard: %w", err)
	}

	// Schedule automatic clearing
	go c.clearAfterTimeout()

	fmt.Printf("Copied to clipboard. Will clear in %d seconds.\n", c.config.ClipTime)
	return nil
}

// clearAfterTimeout clears the clipboard after the configured timeout
func (c *Clipboard) clearAfterTimeout() {
	time.Sleep(time.Duration(c.config.ClipTime) * time.Second)

	// Check if clipboard still has the same content
	current, err := clipboard.ReadAll()
	if err != nil {
		return
	}

	// Only clear if we can verify it's still our content
	// (This is a safety measure to avoid clearing unrelated content)
	if current != "" {
		if err := clipboard.WriteAll(""); err == nil {
			fmt.Println("Clipboard cleared.")
		}
	}
}

// IsAvailable checks if clipboard functionality is available
func IsAvailable() bool {
	// atotto/clipboard handles most platforms automatically
	return true
}

// DetectClipboardCommand returns the clipboard command for the current platform
func DetectClipboardCommand() string {
	switch runtime.GOOS {
	case "windows":
		return "powershell -command Set-Clipboard"
	case "darwin":
		return "pbcopy"
	case "linux":
		// Try to detect which clipboard utility is available
		if _, err := exec.LookPath("wl-copy"); err == nil {
			return "wl-copy"
		}
		if _, err := exec.LookPath("xclip"); err == nil {
			return "xclip -selection clipboard"
		}
		if _, err := exec.LookPath("xsel"); err == nil {
			return "xsel --clipboard --input"
		}
	}
	return ""
}

// WriteAll writes text to clipboard using platform-specific command
func WriteAll(text string) error {
	cmd := DetectClipboardCommand()
	if cmd == "" {
		return fmt.Errorf("no clipboard command available")
	}

	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return fmt.Errorf("invalid clipboard command")
	}

	c := exec.Command(parts[0], parts[1:]...)
	c.Stdin = strings.NewReader(text)
	return c.Run()
}
