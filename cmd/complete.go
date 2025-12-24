package cmd

import (
	"fmt"
	"strconv"
	"time"

	"github.com/spf13/cobra"
)

// completeCmd represents the complete command
var completeCmd = &cobra.Command{
	Use:   "complete [task ID]",
	Short: "Mark a task as complete",
	Long: `Mark a task as complete by providing its ID.

The task will be marked as done and the completion timestamp will be recorded.

Examples:
  taskman complete 1
  taskman complete 5`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Parse task ID
		taskID, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task ID: %s (must be a number)", args[0])
		}

		// Get task
		task, err := taskManager.GetTask(taskID)
		if err != nil {
			return err
		}

		// Check if already completed
		if task.Completed {
			fmt.Printf("⚠️  Task %d is already completed.\n", taskID)
			return nil
		}

		// Mark as complete
		now := time.Now()
		task.Completed = true
		task.CompletedAt = &now

		// Update task
		if err := taskManager.UpdateTask(*task); err != nil {
			return err
		}

		// Display confirmation
		fmt.Printf("✅ Task %d marked as complete!\n", taskID)
		fmt.Printf("   Description: %s\n", task.Description)
		fmt.Printf("   Completed at: %s\n", now.Format("2006-01-02 15:04:05"))

		return nil
	},
}

func init() {
	rootCmd.AddCommand(completeCmd)
}
