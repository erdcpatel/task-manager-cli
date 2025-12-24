package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

// assignCmd represents the assign command
var assignCmd = &cobra.Command{
	Use:   "assign [task ID] [assignee]",
	Short: "Assign a task to a user",
	Long: `Assign a task to a user by providing its ID and the username.

Examples:
  taskman assign 3 alice
  taskman assign 1 bob
`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Parse task ID
		taskID, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task ID: %s (must be a number)", args[0])
		}

		assignee := args[1]
		if assignee == "" {
			return fmt.Errorf("assignee cannot be empty")
		}

		// Get task
		task, err := taskManager.GetTask(taskID)
		if err != nil {
			return err
		}

		// Assign
		task.Assignee = assignee

		if err := taskManager.UpdateTask(*task); err != nil {
			return err
		}

		fmt.Printf("✅ Task %d assigned to @%s\n", taskID, assignee)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(assignCmd)
}
