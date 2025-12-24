package cmd

import (
    "encoding/csv"
    "fmt"
    "os"
    "strings"

    "example.com/task-manager-cli/internal/config"
    "github.com/spf13/cobra"
)

var (
    exportFormat string
    exportFile   string
)

// exportCmd exports tasks to CSV or Markdown
var exportCmd = &cobra.Command{
    Use:   "export",
    Short: "Export tasks to CSV or Markdown",
    Long:  "Export tasks to CSV (default) or Markdown. Use --file to write to a file.",
    RunE: func(cmd *cobra.Command, args []string) error {
        tasks := taskManager.Tasks

        if len(tasks) == 0 {
            fmt.Println("No tasks to export.")
            return nil
        }

        switch strings.ToLower(exportFormat) {
        case "csv", "":
            var out *os.File
            var err error
            if exportFile == "" {
                out = os.Stdout
            } else {
                out, err = os.Create(exportFile)
                if err != nil {
                    return fmt.Errorf("failed to create export file: %w", err)
                }
                defer out.Close()
            }

            w := csv.NewWriter(out)
            defer w.Flush()

            // Header
            w.Write([]string{"ID", "Description", "Priority", "Completed", "Assignee", "Category", "Tags", "Due", "Notes", "CreatedAt"})

            dateFormat := config.GetDateFormat()
            for _, t := range tasks {
                tags := strings.Join(t.Tags, ",")
                due := ""
                if t.DueDate != nil {
                    due = t.DueDate.Format(dateFormat)
                }
                created := t.CreatedAt.Format(dateFormat)
                w.Write([]string{
                    fmt.Sprintf("%d", t.ID),
                    t.Description,
                    t.Priority,
                    fmt.Sprintf("%t", t.Completed),
                    t.Assignee,
                    t.Category,
                    tags,
                    due,
                    t.Notes,
                    created,
                })
            }

            return nil

        case "md", "markdown":
            var out *os.File
            var err error
            if exportFile == "" {
                out = os.Stdout
            } else {
                out, err = os.Create(exportFile)
                if err != nil {
                    return fmt.Errorf("failed to create export file: %w", err)
                }
                defer out.Close()
            }

            dateFormat := config.GetDateFormat()
            // Simple Markdown table
            fmt.Fprintln(out, "| ID | Description | Priority | Completed | Assignee | Category | Tags | Due | Notes | Created |")
            fmt.Fprintln(out, "|---|---|---|---|---|---|---|---|---|---|")
            for _, t := range tasks {
                tags := strings.Join(t.Tags, ",")
                due := ""
                if t.DueDate != nil {
                    due = t.DueDate.Format(dateFormat)
                }
                created := t.CreatedAt.Format(dateFormat)
                fmt.Fprintf(out, "| %d | %s | %s | %t | %s | %s | %s | %s | %s | %s |\n",
                    t.ID, escapePipe(t.Description), t.Priority, t.Completed, t.Assignee, t.Category, tags, due, escapePipe(t.Notes), created)
            }

            return nil

        default:
            return fmt.Errorf("unsupported export format: %s", exportFormat)
        }
    },
}

func escapePipe(s string) string {
    return strings.ReplaceAll(s, "|", "\\|")
}

func init() {
    rootCmd.AddCommand(exportCmd)
    exportCmd.Flags().StringVarP(&exportFormat, "format", "f", "csv", "Export format: csv or md")
    exportCmd.Flags().StringVarP(&exportFile, "file", "o", "", "Output file (default stdout)")
}
