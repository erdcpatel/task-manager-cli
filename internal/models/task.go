package models

import "time"

// Task represents a single task in the task manager.
// This is the core domain model with comprehensive metadata for task management.
type Task struct {
	ID          int        `json:"id"`
	Description string     `json:"description"`
	Priority    string     `json:"priority"`   // "high", "medium", "low"
	Completed   bool       `json:"completed"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"` // Set when task is marked complete
	DueDate     *time.Time `json:"due_date,omitempty"`     // Future enhancement: task deadlines
	Tags        []string   `json:"tags,omitempty"`         // Future enhancement: categorization
	Assignee    string     `json:"assignee,omitempty"`     // Optional single assignee (username)
	Category    string     `json:"category,omitempty"`     // Optional category for the task
	Notes       string     `json:"notes,omitempty"`        // Optional freeform notes for a task
}

// IsValidPriority checks if a priority string is valid
func IsValidPriority(priority string) bool {
	return priority == "high" || priority == "medium" || priority == "low"
}

// GetPriorityEmoji returns an emoji representation of the priority
func (t *Task) GetPriorityEmoji() string {
	switch t.Priority {
	case "high":
		return "🔴"
	case "medium":
		return "🟡"
	case "low":
		return "🟢"
	default:
		return "⚪"
	}
}

// GetStatusEmoji returns an emoji representation of the completion status
func (t *Task) GetStatusEmoji() string {
	if t.Completed {
		return "✅"
	}
	return "⬜"
}
