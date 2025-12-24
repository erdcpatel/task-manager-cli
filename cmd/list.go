package cmd

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"example.com/task-manager-cli/internal/config"
	"example.com/task-manager-cli/internal/models"
	"github.com/spf13/cobra"
)

var (
	listAll      bool
	listPriority string
	listAssignee string
	listTags     string
	listCategory string
	listOverdue  bool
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

		// Optionally filter by assignee
		if listAssignee != "" {
			filtered := make([]models.Task, 0, len(tasks))
			for _, t := range tasks {
				if t.Assignee == listAssignee {
					filtered = append(filtered, t)
				}
			}
			tasks = filtered
		}

		// Optionally filter by category
		if listCategory != "" {
			filtered := make([]models.Task, 0, len(tasks))
			for _, t := range tasks {
				if strings.EqualFold(t.Category, listCategory) {
					filtered = append(filtered, t)
				}
			}
			tasks = filtered
		}

		// Optionally filter by tags (comma-separated; match any)
		if listTags != "" {
			wanted := []string{}
			for _, r := range strings.Split(listTags, ",") {
				if s := strings.TrimSpace(r); s != "" {
					wanted = append(wanted, s)
				}
			}
			if len(wanted) > 0 {
				filtered := make([]models.Task, 0, len(tasks))
				for _, t := range tasks {
					for _, tag := range t.Tags {
						for _, w := range wanted {
							if strings.EqualFold(tag, w) {
								filtered = append(filtered, t)
								goto NextTaskTag
							}
						}
					}
				NextTaskTag:
				}
				tasks = filtered
			}
		}

		// Optionally filter overdue tasks
		if listOverdue {
			now := time.Now()
			filtered := make([]models.Task, 0, len(tasks))
			for _, t := range tasks {
				if t.DueDate != nil && t.DueDate.Before(now) && !t.Completed {
					filtered = append(filtered, t)
				}
			}
			tasks = filtered
		}

		// Check if there are any tasks
		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
			return nil
		}

		// Display tasks in a formatted table
		showEmoji := config.GetShowEmoji()
		dateFormat := config.GetDateFormat()

		// tabwidth set to 8 and padding 2 for stable alignment across terminals
		// Build rows and compute column widths for a stable table
		// Description should be the second column
		headers := []string{"ID", "Description", "Status", "Priority", "Assignee", "Category", "Tags", "Due", "Created"}

		type rowData struct {
			vals      []string // length matches headers
			descLines []string // wrapped description lines
		}

		rows := make([]rowData, 0, len(tasks)+1)

		// Helper to wrap description into rune-safe lines of max width using soft word-wrapping
		maxDesc := 30
		wrapDesc := func(s string, w int) []string {
			if s == "" {
				return []string{""}
			}
			// split on whitespace to preserve words
			parts := strings.Fields(s)
			lines := make([]string, 0)
			var cur []rune

			flush := func() {
				if len(cur) == 0 {
					return
				}
				lines = append(lines, string(cur))
				cur = nil
			}

			for i, p := range parts {
				pr := []rune(p)
				// if current line empty and word longer than width, break the word
				if len(cur) == 0 && len(pr) > w {
					// break word into chunks
					for j := 0; j < len(pr); j += w {
						end := j + w
						if end > len(pr) {
							end = len(pr)
						}
						seg := pr[j:end]
						if end < len(pr) {
							// add ellipsis to indicate continuation
							if len(seg) > 1 {
								seg = append(seg[:len(seg)-1], '…')
							}
						}
						lines = append(lines, string(seg))
					}
					// if not last part, prepare for next word
					if i < len(parts)-1 {
						// continue to next word
						continue
					}
				}

				// try to append word to current line
				// account for space if cur not empty
				needed := len(pr)
				if len(cur) > 0 {
					needed += 1 // space
				}

				if len(cur)+needed <= w {
					if len(cur) > 0 {
						cur = append(cur, ' ')
					}
					cur = append(cur, pr...)
				} else {
					// flush current and start new line with word
					flush()
					if len(pr) > w {
						// word itself too long, break it
						for j := 0; j < len(pr); j += w {
							end := j + w
							if end > len(pr) {
								end = len(pr)
							}
							seg := pr[j:end]
							if end < len(pr) {
								if len(seg) > 1 {
									seg = append(seg[:len(seg)-1], '…')
								}
							}
							lines = append(lines, string(seg))
						}
					} else {
						cur = append(cur, pr...)
					}
				}
			}

			// flush remaining
			flush()

			if len(lines) == 0 {
				return []string{""}
			}
			return lines
		}

		// Header row (no wrapping)
		rows = append(rows, rowData{vals: []string{headers[0], headers[1], headers[2], headers[3], headers[4], headers[5], headers[6], headers[7], headers[8]}, descLines: []string{headers[1]}})

		// Ensure assignee filtering already applied earlier; build rows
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

			assignee := ""
			if task.Assignee != "" {
				assignee = "@" + task.Assignee
			}
			category := task.Category
			tags := ""
			if len(task.Tags) > 0 {
				tags = strings.Join(task.Tags, ",")
			}
			due := ""
			if task.DueDate != nil {
				due = task.DueDate.Format(dateFormat)
			}

			vals := []string{
				fmt.Sprintf("%d", task.ID),
				task.Description,
				statusEmoji + status,
				priorityEmoji + task.Priority,
				assignee,
				category,
				tags,
				due,
				task.CreatedAt.Format(dateFormat),
			}
			rows = append(rows, rowData{vals: vals, descLines: wrapDesc(task.Description, maxDesc)})
		}
		// Compute max width per column (taking wrapped description lines into account)
		colCount := len(headers)
		colWidths := make([]int, colCount)
		// initialize with header widths
		for i := 0; i < colCount; i++ {
			colWidths[i] = len(headers[i])
		}

		for _, r := range rows[1:] { // skip header which already accounted
			// non-description columns
			for j := 0; j < colCount; j++ {
				if j == 1 {
					// description lines (now index 1)
					for _, dl := range r.descLines {
						if l := len(dl); l > colWidths[j] {
							colWidths[j] = l
						}
					}
				} else {
					if l := len(r.vals[j]); l > colWidths[j] {
						colWidths[j] = l
					}
				}
			}
		}

		// Enforce max width for description column (index 1)
		if colWidths[1] > maxDesc {
			colWidths[1] = maxDesc
		}

		// Build a printf format string
		parts := make([]string, colCount)
		for i, w := range colWidths {
			parts[i] = "% -" + strconv.Itoa(w) + "s"
		}
		format := strings.Join(parts, "  ") + "\n"

		// Helper to convert []string to []interface{}
		toIface := func(ss []string) []interface{} {
			out := make([]interface{}, len(ss))
			for i, s := range ss {
				out[i] = s
			}
			return out
		}

		// Print header
		fmt.Printf(format, toIface(rows[0].vals)...)
		// Print separator
		sepParts := make([]string, colCount)
		for j, w := range colWidths {
			sepParts[j] = strings.Repeat("-", w)
		}
		fmt.Printf(format, toIface(sepParts)...)

		// Print rows with wrapped description (multi-line)
		for _, r := range rows[1:] {
			lines := len(r.descLines)
			if lines == 0 {
				lines = 1
			}
			for ln := 0; ln < lines; ln++ {
				out := make([]string, colCount)
				for j := 0; j < colCount; j++ {
					if j == 1 {
						if ln < len(r.descLines) {
							out[j] = r.descLines[ln]
						} else {
							out[j] = ""
						}
					} else {
						if ln == 0 {
							out[j] = r.vals[j]
						} else {
							out[j] = ""
						}
					}
				}
				// ensure description line respects maxDesc (index 1)
				if len(out[1]) > colWidths[1] {
					// truncate rune-safe
					rs := []rune(out[1])
					out[1] = string(rs[:colWidths[1]-1]) + "…"
				}
				fmt.Printf(format, toIface(out)...)
			}
		}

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
	listCmd.Flags().StringVarP(&listAssignee, "assignee", "s", "", "Filter by assignee (username)")
	listCmd.Flags().StringVarP(&listTags, "tags", "t", "", "Filter by comma-separated tags (match any)")
	listCmd.Flags().StringVar(&listCategory, "category", "", "Filter by category")
	listCmd.Flags().BoolVar(&listOverdue, "overdue", false, "Show only overdue tasks (pending only)")
}
