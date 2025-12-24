package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete [task ID]",
	Short: "Delete a task",
	Long: `Delete a task permanently by providing its ID.

This action cannot be undone. The task will be removed from your task list.

Examples:
  taskman delete 1
  taskman delete 5`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Parse task ID
		taskID, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task ID: %s (must be a number)", args[0])
		}

		// Get task for confirmation message
		task, err := taskManager.GetTask(taskID)
		if err != nil {
			return err
		}

		description := task.Description

		// Delete task
		if err := taskManager.DeleteTask(taskID); err != nil {
			return err
		}

		// Display confirmation
		fmt.Printf("🗑️  Task %d deleted successfully!\n", taskID)
		fmt.Printf("   Description: %s\n", description)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
