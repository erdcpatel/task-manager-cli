package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"example.com/task-manager-cli/internal/config"
	"example.com/task-manager-cli/internal/models"
	"github.com/spf13/cobra"
)

var (
	listAll      bool
	listPriority string
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List tasks",
	Long: `List all tasks or filter them by status or priority.

By default, only pending (incomplete) tasks are shown.
Use --all to include completed tasks.
Use --priority to filter by priority level.

Examples:
  taskman list
  taskman list --all
  taskman list --priority high
  taskman list -a -p medium`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Get tasks based on filters
		var tasks []models.Task
		if listPriority != "" {
			// Validate priority
			if !models.IsValidPriority(listPriority) {
				return fmt.Errorf("invalid priority: %s (must be high, medium, or low)", listPriority)
			}
			tasks = taskManager.GetTasksByPriority(listPriority, listAll)
		} else if listAll {
			tasks = taskManager.Tasks
		} else {
			tasks = taskManager.GetPendingTasks()
		}

		// Check if there are any tasks
		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
			return nil
		}

		// Display tasks in a formatted table
		showEmoji := config.GetShowEmoji()
		dateFormat := config.GetDateFormat()

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		
		// Print header
		if showEmoji {
			fmt.Fprintln(w, "ID\tStatus\tPriority\tDescription\tCreated")
		} else {
			fmt.Fprintln(w, "ID\tStatus\tPriority\tDescription\tCreated")
		}
		fmt.Fprintln(w, "---\t------\t--------\t-----------\t-------")

		// Print tasks
		for _, task := range tasks {
			status := "Pending"
			if task.Completed {
				status = "Done"
			}

			statusEmoji := ""
			priorityEmoji := ""
			if showEmoji {
				statusEmoji = task.GetStatusEmoji() + " "
				priorityEmoji = task.GetPriorityEmoji() + " "
			}

			fmt.Fprintf(w, "%d\t%s%s\t%s%s\t%s\t%s\n",
				task.ID,
				statusEmoji,
				status,
				priorityEmoji,
				task.Priority,
				task.Description,
				task.CreatedAt.Format(dateFormat),
			)
		}

		w.Flush()

		// Print summary
		fmt.Printf("\nTotal: %d tasks", len(tasks))
		if !listAll {
			fmt.Printf(" (pending only, use --all to see completed tasks)")
		}
		fmt.Println()

		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)

	// Local flags for list command
	listCmd.Flags().BoolVarP(&listAll, "all", "a", false, "Show all tasks including completed")
	listCmd.Flags().StringVarP(&listPriority, "priority", "p", "", "Filter by priority (high, medium, low)")
}
