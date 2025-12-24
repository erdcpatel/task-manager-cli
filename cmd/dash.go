package cmd

import (
	"example.com/task-manager-cli/ui"
	"github.com/spf13/cobra"
)

// dashCmd represents the dash command
var dashCmd = &cobra.Command{
	Use:   "dash",
	Short: "Launch interactive task dashboard",
	Long: `Launch an interactive terminal user interface (TUI) dashboard for managing tasks.

The dashboard provides a visual interface with the following features:
  - View all tasks in a scrollable list
  - Toggle task completion with SPACE
  - Delete tasks with 'd'
  - Add new tasks with 'a'
  - Filter and search tasks with '/'
  - Real-time task statistics

Key Bindings:
  ↑/k       Move up
  ↓/j       Move down
  space     Toggle task completion
  d         Delete selected task
  a         Add new task
  /         Filter tasks
  q/Ctrl+C  Quit dashboard

Example:
  taskman dash`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Launch TUI
		return ui.StartTUI(taskManager)
	},
}

func init() {
	rootCmd.AddCommand(dashCmd)
}
