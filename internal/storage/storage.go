package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"example.com/task-manager-cli/internal/models"
)

// TaskManager manages the collection of tasks and provides persistence operations.
// This is the repository layer for task data.
type TaskManager struct {
	Tasks    []models.Task `json:"tasks"`
	NextID   int           `json:"next_id"`
	FilePath string        `json:"-"` // Not serialized to JSON
}

// NewTaskManager creates a new TaskManager instance
func NewTaskManager(filePath string) *TaskManager {
	return &TaskManager{
		Tasks:    make([]models.Task, 0),
		NextID:   1,
		FilePath: filePath,
	}
}

// LoadTasks loads tasks from the JSON file.
// Returns a new TaskManager if the file doesn't exist yet.
func LoadTasks(filePath string) (*TaskManager, error) {
	// Create directory if it doesn't exist
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		// Return new empty task manager
		return NewTaskManager(filePath), nil
	}

	// Read file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read tasks file: %w", err)
	}

	// Parse JSON
	var tm TaskManager
	if err := json.Unmarshal(data, &tm); err != nil {
		return nil, fmt.Errorf("failed to parse tasks file: %w", err)
	}

	tm.FilePath = filePath
	return &tm, nil
}

// SaveTasks saves the task manager state to the JSON file.
func SaveTasks(tm *TaskManager) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(tm.FilePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Marshal to JSON with pretty printing
	data, err := json.MarshalIndent(tm, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal tasks: %w", err)
	}

	// Write to file
	if err := os.WriteFile(tm.FilePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write tasks file: %w", err)
	}

	return nil
}

// AddTask adds a new task to the manager
func (tm *TaskManager) AddTask(task models.Task) {
	task.ID = tm.NextID
	tm.NextID++
	tm.Tasks = append(tm.Tasks, task)
}

// GetTask retrieves a task by ID
func (tm *TaskManager) GetTask(id int) (*models.Task, error) {
	for i := range tm.Tasks {
		if tm.Tasks[i].ID == id {
			return &tm.Tasks[i], nil
		}
	}
	return nil, fmt.Errorf("task with ID %d not found", id)
}

// UpdateTask updates an existing task
func (tm *TaskManager) UpdateTask(task models.Task) error {
	for i := range tm.Tasks {
		if tm.Tasks[i].ID == task.ID {
			tm.Tasks[i] = task
			return nil
		}
	}
	return fmt.Errorf("task with ID %d not found", task.ID)
}

// DeleteTask removes a task by ID
func (tm *TaskManager) DeleteTask(id int) error {
	for i := range tm.Tasks {
		if tm.Tasks[i].ID == id {
			tm.Tasks = append(tm.Tasks[:i], tm.Tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("task with ID %d not found", id)
}

// GetPendingTasks returns all incomplete tasks
func (tm *TaskManager) GetPendingTasks() []models.Task {
	pending := make([]models.Task, 0)
	for _, task := range tm.Tasks {
		if !task.Completed {
			pending = append(pending, task)
		}
	}
	return pending
}

// GetCompletedTasks returns all completed tasks
func (tm *TaskManager) GetCompletedTasks() []models.Task {
	completed := make([]models.Task, 0)
	for _, task := range tm.Tasks {
		if task.Completed {
			completed = append(completed, task)
		}
	}
	return completed
}

// GetTasksByPriority returns tasks filtered by priority
func (tm *TaskManager) GetTasksByPriority(priority string, includeCompleted bool) []models.Task {
	filtered := make([]models.Task, 0)
	for _, task := range tm.Tasks {
		if task.Priority == priority && (includeCompleted || !task.Completed) {
			filtered = append(filtered, task)
		}
	}
	return filtered
}
