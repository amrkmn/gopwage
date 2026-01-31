package qrcode

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/skip2/go-qrcode"
)

// Display displays a QR code in the terminal
func Display(text string) error {
	// Generate QR code
	q, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		return fmt.Errorf("failed to generate QR code: %w", err)
	}

	// Print to terminal
	fmt.Println(q.ToSmallString(false))
	return nil
}

// DisplayImage displays a QR code as an image (opens in default viewer)
func DisplayImage(text string) error {
	// Generate QR code to temp file
	tmpFile, err := os.CreateTemp("", "gopwage-qr-*.png")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())

	if err := qrcode.WriteFile(text, qrcode.Medium, 256, tmpFile.Name()); err != nil {
		return fmt.Errorf("failed to write QR code: %w", err)
	}

	tmpFile.Close()

	// Open with default viewer
	return openImage(tmpFile.Name())
}

// openImage opens an image with the default viewer based on OS
func openImage(path string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", path)
	case "linux":
		// Try different image viewers
		viewers := []string{"xdg-open", "eog", "feh", "display"}
		for _, viewer := range viewers {
			if _, err := exec.LookPath(viewer); err == nil {
				cmd = exec.Command(viewer, path)
				break
			}
		}
	default:
		return fmt.Errorf("unsupported platform for image display")
	}

	if cmd == nil {
		return fmt.Errorf("no suitable image viewer found")
	}

	return cmd.Start()
}
