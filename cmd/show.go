package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"example.com/task-manager-cli/internal/config"
	"github.com/spf13/cobra"
)

// showCmd displays full details for a specific task by ID
var showCmd = &cobra.Command{
	Use:   "show <id>",
	Short: "Show full details for a task",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid id: %v", err)
		}

		task, err := taskManager.GetTask(id)
		if err != nil {
			return fmt.Errorf("task %d not found", id)
		}

		dateFormat := config.GetDateFormat()
		emoji := ""
		if config.GetShowEmoji() {
			emoji = task.GetPriorityEmoji() + " "
		}

		fmt.Printf("ID: %d\n", task.ID)
		fmt.Printf("Description: %s\n", task.Description)
		fmt.Printf("Priority: %s%s\n", emoji, task.Priority)
		fmt.Printf("Completed: %t\n", task.Completed)
		if task.Assignee != "" {
			fmt.Printf("Assignee: @%s\n", task.Assignee)
		}
		if task.Category != "" {
			fmt.Printf("Category: %s\n", task.Category)
		}
		if len(task.Tags) > 0 {
			fmt.Printf("Tags: %s\n", strings.Join(task.Tags, ","))
			fmt.Println()
		}
		if task.DueDate != nil {
			fmt.Printf("Due: %s\n", task.DueDate.Format(dateFormat))
		}
		if task.Notes != "" {
			fmt.Printf("Notes:\n%s\n", task.Notes)
		}
		fmt.Printf("Created: %s\n", task.CreatedAt.Format(dateFormat))
		if task.CompletedAt != nil {
			fmt.Printf("CompletedAt: %s\n", task.CompletedAt.Format(dateFormat))
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
}
