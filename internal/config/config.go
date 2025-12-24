package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// SetupConfig initializes Viper with the 12-factor app configuration pattern.
// Priority order: Flags > Environment Variables > Config File > Defaults
func SetupConfig(cfgFile string) error {
	// Set defaults
	setDefaults()

	// If a config file is specified, use it
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		// Get user home directory
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get home directory: %w", err)
		}

		// Search for config in home directory and current directory
		viper.AddConfigPath(home)
		viper.AddConfigPath(".")
		viper.SetConfigType("yaml")
		viper.SetConfigName(".taskman")
	}

	// Bind environment variables with TASKMAN_ prefix
	viper.SetEnvPrefix("TASKMAN")
	viper.AutomaticEnv()

	// Read config file if it exists (not an error if it doesn't)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			// Config file was found but another error occurred
			return fmt.Errorf("failed to read config file: %w", err)
		}
		// Config file not found; using defaults and env vars
	}

	return nil
}

// setDefaults sets default configuration values
func setDefaults() {
	// Get user home directory for default paths
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}

	// Storage defaults
	defaultStoragePath := filepath.Join(home, ".taskman", "tasks.json")
	viper.SetDefault("storage.file", defaultStoragePath)

	// Task defaults
	viper.SetDefault("task.default_priority", "medium")

	// Display defaults
	viper.SetDefault("display.show_emoji", true)
	viper.SetDefault("display.date_format", "2006-01-02")

	// TUI defaults
	viper.SetDefault("tui.theme", "default")
}

// GetStorageFile returns the configured storage file path
func GetStorageFile() string {
	return viper.GetString("storage.file")
}

// GetDefaultPriority returns the default priority for new tasks
func GetDefaultPriority() string {
	priority := viper.GetString("task.default_priority")
	if priority == "" {
		return "medium"
	}
	return priority
}

// GetShowEmoji returns whether to show emoji in output
func GetShowEmoji() bool {
	return viper.GetBool("display.show_emoji")
}

// GetDateFormat returns the configured date format
func GetDateFormat() string {
	return viper.GetString("display.date_format")
}
