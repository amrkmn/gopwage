package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
)

// Config holds all configuration settings for gopwage
type Config struct {
	// Directories
	PassageDir     string
	IdentitiesFile string
	RecipientsFile string
	Recipients     string
	ExtensionsDir  string

	// Settings
	ClipTime        int
	GeneratedLength int
	CharacterSet    string

	// Platform-specific
	IsWindows bool
}

// Load loads configuration from environment variables with defaults
func Load() *Config {
	isWindows := runtime.GOOS == "windows"

	passageDir := getEnvOrDefault("PASSAGE_DIR", defaultStoreDir(isWindows))
	identitiesFile := getEnvOrDefault("PASSAGE_IDENTITIES_FILE", defaultIdentitiesFile(isWindows))
	extensionsDir := getEnvOrDefault("PASSAGE_EXTENSIONS_DIR", defaultExtensionsDir(isWindows))

	clipTime, _ := strconv.Atoi(getEnvOrDefault("PASSWORD_STORE_CLIP_TIME", "45"))
	genLength, _ := strconv.Atoi(getEnvOrDefault("PASSWORD_STORE_GENERATED_LENGTH", "25"))

	return &Config{
		PassageDir:      passageDir,
		IdentitiesFile:  identitiesFile,
		RecipientsFile:  os.Getenv("PASSAGE_RECIPIENTS_FILE"),
		Recipients:      os.Getenv("PASSAGE_RECIPIENTS"),
		ExtensionsDir:   extensionsDir,
		ClipTime:        clipTime,
		GeneratedLength: genLength,
		CharacterSet:    getEnvOrDefault("PASSWORD_STORE_CHARACTER_SET", "[:punct:][:alnum:]"),
		IsWindows:       isWindows,
	}
}

// defaultStoreDir returns the default store directory based on OS
func defaultStoreDir(isWindows bool) string {
	if isWindows {
		return filepath.Join(os.Getenv("USERPROFILE"), ".passage", "store")
	}
	return filepath.Join(os.Getenv("HOME"), ".passage", "store")
}

// defaultIdentitiesFile returns the default identities file based on OS
func defaultIdentitiesFile(isWindows bool) string {
	if isWindows {
		return filepath.Join(os.Getenv("USERPROFILE"), ".passage", "identities")
	}
	return filepath.Join(os.Getenv("HOME"), ".passage", "identities")
}

// defaultExtensionsDir returns the default extensions directory based on OS
func defaultExtensionsDir(isWindows bool) string {
	if isWindows {
		return filepath.Join(os.Getenv("USERPROFILE"), ".passage", "extensions")
	}
	return filepath.Join(os.Getenv("HOME"), ".passage", "extensions")
}

// getEnvOrDefault returns the value of an environment variable or a default value
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
