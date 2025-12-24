package cmd

import (
    "fmt"
    "strconv"

    
    "github.com/spf13/cobra"
)

var (
    // notes command uses subcommands; no top-level flags
)

// notesCmd is the parent command for notes operations
var notesCmd = &cobra.Command{
    Use:   "notes",
    Short: "Manage task notes",
    Long:  "Add, view, or clear freeform notes attached to tasks.",
}

// notesAddCmd adds or replaces notes for a task
var notesAddCmd = &cobra.Command{
    Use:   "add <id> <note>",
    Short: "Add or update notes for a task",
    Args:  cobra.MinimumNArgs(2),
    RunE: func(cmd *cobra.Command, args []string) error {
        id, err := strconv.Atoi(args[0])
        if err != nil {
            return fmt.Errorf("invalid id: %v", err)
        }

        note := args[1]
        // Join remaining args if note contains spaces
        if len(args) > 2 {
            for _, p := range args[2:] {
                note += " " + p
            }
        }

        t, err := taskManager.GetTask(id)
        if err != nil {
            return fmt.Errorf("task %d not found", id)
        }

        t.Notes = note
        if err := taskManager.UpdateTask(*t); err != nil {
            return fmt.Errorf("failed to update task: %w", err)
        }

        fmt.Printf("✅ Notes updated for task %d\n", id)
        return nil
    },
}

// notesViewCmd shows notes for a task
var notesViewCmd = &cobra.Command{
    Use:   "view <id>",
    Short: "View notes for a task",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        id, err := strconv.Atoi(args[0])
        if err != nil {
            return fmt.Errorf("invalid id: %v", err)
        }

        t, err := taskManager.GetTask(id)
        if err != nil {
            return fmt.Errorf("task %d not found", id)
        }

        if t.Notes == "" {
            fmt.Printf("No notes for task %d\n", id)
            return nil
        }

        fmt.Printf("Notes for task %d:\n%s\n", id, t.Notes)
        return nil
    },
}

// notesClearCmd clears notes for a task
var notesClearCmd = &cobra.Command{
    Use:   "clear <id>",
    Short: "Clear notes for a task",
    Args:  cobra.ExactArgs(1),
    RunE: func(cmd *cobra.Command, args []string) error {
        id, err := strconv.Atoi(args[0])
        if err != nil {
            return fmt.Errorf("invalid id: %v", err)
        }

        t, err := taskManager.GetTask(id)
        if err != nil {
            return fmt.Errorf("task %d not found", id)
        }

        t.Notes = ""
        if err := taskManager.UpdateTask(*t); err != nil {
            return fmt.Errorf("failed to update task: %w", err)
        }

        fmt.Printf("✅ Notes cleared for task %d\n", id)
        return nil
    },
}

func init() {
    rootCmd.AddCommand(notesCmd)
    notesCmd.AddCommand(notesAddCmd)
    notesCmd.AddCommand(notesViewCmd)
    notesCmd.AddCommand(notesClearCmd)
}
