package cmd

import (
	"fmt"
	"strings"
	"time"

	"example.com/task-manager-cli/internal/config"
	"example.com/task-manager-cli/internal/models"
	"github.com/spf13/cobra"
)

var (
	addPriority string
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add [description]",
	Short: "Add a new task",
	Long: `Add a new task to your task list.

The task description is required and can be multiple words.
You can optionally specify a priority level using the --priority flag.

Examples:
  taskman add "Buy groceries"
  taskman add "Finish project report" --priority high
  taskman add "Call dentist" -p low`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Join all arguments to form the description
		description := strings.Join(args, " ")

		// Validate priority
		if !models.IsValidPriority(addPriority) {
			return fmt.Errorf("invalid priority: %s (must be high, medium, or low)", addPriority)
		}

		// Create new task
		task := models.Task{
			Description: description,
			Priority:    addPriority,
			Completed:   false,
			CreatedAt:   time.Now(),
			Tags:        []string{},
		}

		// Add task to manager (this sets the ID)
		taskManager.AddTask(task)

		// Get the newly added task with its ID
		addedTask := taskManager.Tasks[len(taskManager.Tasks)-1]

		// Display confirmation
		emoji := ""
		if config.GetShowEmoji() {
			emoji = addedTask.GetPriorityEmoji() + " "
		}
		fmt.Printf("✅ Task added successfully!\n")
		fmt.Printf("   ID: %d\n", addedTask.ID)
		fmt.Printf("   Description: %s\n", description)
		fmt.Printf("   Priority: %s%s\n", emoji, addPriority)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	// Local flags for add command
	addCmd.Flags().StringVarP(&addPriority, "priority", "p", config.GetDefaultPriority(), "Task priority (high, medium, low)")
}
