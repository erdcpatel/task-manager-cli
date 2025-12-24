package cmd

import (
	"fmt"
	"os"

	"example.com/task-manager-cli/internal/config"
	"example.com/task-manager-cli/internal/storage"
	"github.com/spf13/cobra"
)

var (
	cfgFile     string
	taskManager *storage.TaskManager
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "taskman",
	Short: "A production-ready task manager CLI",
	Long: `taskman is a comprehensive task management CLI tool built with Cobra and Bubble Tea.
It provides both traditional command-line operations and an interactive TUI dashboard
for managing your tasks efficiently.

Features:
  - Add, list, complete, and delete tasks
  - Priority levels (high, medium, low)
  - Persistent JSON storage
  - Interactive dashboard with Bubble Tea
  - Multi-layered configuration (flags, env vars, config files)`,
	// PersistentPreRunE runs before any command and loads configuration and tasks
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Setup configuration using Viper (12-factor app pattern)
		if err := config.SetupConfig(cfgFile); err != nil {
			return fmt.Errorf("failed to setup configuration: %w", err)
		}

		// Load tasks from storage
		storageFile := config.GetStorageFile()
		tm, err := storage.LoadTasks(storageFile)
		if err != nil {
			return fmt.Errorf("failed to load tasks: %w", err)
		}
		taskManager = tm

		return nil
	},
	// PersistentPostRun runs after any command and saves tasks
	PersistentPostRun: func(cmd *cobra.Command, args []string) {
		// Save tasks to storage
		if taskManager != nil {
			if err := storage.SaveTasks(taskManager); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to save tasks: %v\n", err)
			}
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Global persistent flags (available to all commands)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.taskman.yaml)")
}
