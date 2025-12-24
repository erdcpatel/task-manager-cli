package ui

import (
	"fmt"
	"io"
	"strings"
	"time"

	"example.com/task-manager-cli/internal/models"
	"example.com/task-manager-cli/internal/storage"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Styles for the TUI
var (
	titleStyle = lipgloss.NewStyle().
			MarginLeft(2).
			Foreground(lipgloss.Color("62")).
			Bold(true)

	statusBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Background(lipgloss.Color("235"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	selectedItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("170")).
				Bold(true)
)

// taskItem implements list.Item for displaying tasks
type taskItem struct {
	task models.Task
}

func (i taskItem) FilterValue() string { return i.task.Description }
func (i taskItem) Title() string {
	status := "⬜"
	if i.task.Completed {
		status = "✅"
	}
	priority := i.task.GetPriorityEmoji()
	return fmt.Sprintf("%s %s %s", status, priority, i.task.Description)
}
func (i taskItem) Description() string {
	created := i.task.CreatedAt.Format("2006-01-02 15:04")
	// Helper pieces
	assignee := ""
	if i.task.Assignee != "" {
		assignee = fmt.Sprintf(" | Assignee: @%s", i.task.Assignee)
	}
	cat := ""
	if i.task.Category != "" {
		cat = fmt.Sprintf(" | Category: %s", i.task.Category)
	}
	tags := ""
	if len(i.task.Tags) > 0 {
		tags = fmt.Sprintf(" | Tags: %s", strings.Join(i.task.Tags, ","))
	}
	due := ""
	if i.task.DueDate != nil {
		due = fmt.Sprintf(" | Due: %s", i.task.DueDate.Format("2006-01-02"))
	}

	if i.task.Completed && i.task.CompletedAt != nil {
		completed := i.task.CompletedAt.Format("2006-01-02 15:04")
		return fmt.Sprintf("ID: %d | Created: %s | Completed: %s%s%s%s%s", i.task.ID, created, completed, assignee, cat, tags, due)
	}

	return fmt.Sprintf("ID: %d | Priority: %s | Created: %s%s%s%s%s", i.task.ID, i.task.Priority, created, assignee, cat, tags, due)
}

// Custom item delegate for rendering
type itemDelegate struct{}

func (d itemDelegate) Height() int                             { return 2 }
func (d itemDelegate) Spacing() int                            { return 1 }
func (d itemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(taskItem)
	if !ok {
		return
	}

	title := i.Title()
	desc := i.Description()

	if index == m.Index() {
		title = selectedItemStyle.Render("> " + title)
		desc = selectedItemStyle.Render("  " + desc)
	} else {
		title = "  " + title
		desc = "  " + desc
	}

	fmt.Fprintf(w, "%s\n%s", title, desc)
}

// Mode represents the current UI mode
type mode int

const (
	modeList mode = iota
	modeAdd
	modeAssign
	modeNotes
)

// model represents the Bubble Tea application model
type model struct {
	list        list.Model
	taskManager *storage.TaskManager
	mode        mode
	textInput   textinput.Model
	width       int
	height      int
	quitting    bool
	message     string
}

// StartTUI initializes and starts the Bubble Tea TUI
func StartTUI(tm *storage.TaskManager) error {
	// Convert tasks to list items
	items := make([]list.Item, len(tm.Tasks))
	for i, task := range tm.Tasks {
		items[i] = taskItem{task: task}
	}

	// Create list
	l := list.New(items, itemDelegate{}, 0, 0)
	l.Title = "📋 Task Manager Dashboard"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.Styles.Title = titleStyle

	// Create text input for adding tasks
	ti := textinput.New()
	ti.Placeholder = "Enter task description..."
	ti.Focus()
	ti.CharLimit = 200
	ti.Width = 50

	// Create model
	m := model{
		list:        l,
		taskManager: tm,
		mode:        modeList,
		textInput:   ti,
	}

	// Start program
	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		return err
	}

	// Save tasks after TUI exits
	finalM := finalModel.(model)
	if err := storage.SaveTasks(finalM.taskManager); err != nil {
		return fmt.Errorf("failed to save tasks: %w", err)
	}

	return nil
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Handle mode-specific keys
		if m.mode == modeAdd {
			return m.updateAddMode(msg)
		}
		if m.mode == modeAssign {
			return m.updateAssignMode(msg)
		}
		if m.mode == modeNotes {
			return m.updateNotesMode(msg)
		}

		// Handle global keys in list mode
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit

		case "a":
			// Switch to add mode
			m.mode = modeAdd
			m.textInput.Reset()
			m.textInput.Focus()
			m.message = ""
			return m, textinput.Blink

		case "A":
			// Switch to assign mode for selected task
			if _, ok := m.list.SelectedItem().(taskItem); ok {
				m.mode = modeAssign
				m.textInput.Reset()
				m.textInput.Placeholder = "Assign to (username)..."
				m.textInput.Focus()
				m.message = ""
				return m, textinput.Blink
			}

		case "n":
			// Switch to notes mode for selected task
			if _, ok := m.list.SelectedItem().(taskItem); ok {
				m.mode = modeNotes
				m.textInput.Reset()
				m.textInput.Placeholder = "Enter notes..."
				m.textInput.Focus()
				m.message = ""
				return m, textinput.Blink
			}

		case " ":
			// Toggle completion
			return m.toggleCompletion()

		case "d":
			// Delete task
			return m.deleteTask()
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width, msg.Height-4)
		return m, nil
	}

	// Update list
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) updateAddMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		// Cancel add mode
		m.mode = modeList
		m.message = ""
		return m, nil

	case "enter":
		// Add task
		description := strings.TrimSpace(m.textInput.Value())
		if description == "" {
			m.message = "⚠️  Description cannot be empty"
			return m, nil
		}

		// Create new task
		task := models.Task{
			Description: description,
			Priority:    "medium",
			Completed:   false,
			CreatedAt:   time.Now(),
			Tags:        []string{},
		}

		// Add to task manager
		m.taskManager.AddTask(task)

		// Update list
		items := make([]list.Item, len(m.taskManager.Tasks))
		for i, t := range m.taskManager.Tasks {
			items[i] = taskItem{task: t}
		}
		m.list.SetItems(items)

		// Return to list mode
		m.mode = modeList
		m.message = fmt.Sprintf("✅ Added task: %s", description)
		return m, nil
	}

	// Update text input
	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m model) updateAssignMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		// Cancel assign mode
		m.mode = modeList
		m.message = ""
		return m, nil

	case "enter":
		// Assign selected task
		assignee := strings.TrimSpace(m.textInput.Value())
		if assignee == "" {
			m.message = "⚠️  Assignee cannot be empty"
			return m, nil
		}

		if i, ok := m.list.SelectedItem().(taskItem); ok {
			task, err := m.taskManager.GetTask(i.task.ID)
			if err != nil {
				m.message = fmt.Sprintf("⚠️  Error: %v", err)
				return m, nil
			}

			task.Assignee = assignee
			if err := m.taskManager.UpdateTask(*task); err != nil {
				m.message = fmt.Sprintf("⚠️  Error: %v", err)
				return m, nil
			}

			// Refresh list items
			items := make([]list.Item, len(m.taskManager.Tasks))
			for i, t := range m.taskManager.Tasks {
				items[i] = taskItem{task: t}
			}
			m.list.SetItems(items)

			m.mode = modeList
			m.message = fmt.Sprintf("✅ Assigned task %d to @%s", task.ID, assignee)
			return m, nil
		}
	}

	// Update text input
	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m model) updateNotesMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeList
		m.message = ""
		return m, nil

	case "enter":
		// Save notes for selected task
		note := strings.TrimSpace(m.textInput.Value())

		if i, ok := m.list.SelectedItem().(taskItem); ok {
			task, err := m.taskManager.GetTask(i.task.ID)
			if err != nil {
				m.message = fmt.Sprintf("⚠️  Error: %v", err)
				return m, nil
			}

			task.Notes = note
			if err := m.taskManager.UpdateTask(*task); err != nil {
				m.message = fmt.Sprintf("⚠️  Error: %v", err)
				return m, nil
			}

			// Refresh list items
			items := make([]list.Item, len(m.taskManager.Tasks))
			for i, t := range m.taskManager.Tasks {
				items[i] = taskItem{task: t}
			}
			m.list.SetItems(items)

			m.mode = modeList
			m.message = fmt.Sprintf("✅ Notes saved for task %d", task.ID)
			return m, nil
		}
	}

	// Update text input
	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m model) toggleCompletion() (tea.Model, tea.Cmd) {
	if i, ok := m.list.SelectedItem().(taskItem); ok {
		// Get task
		task, err := m.taskManager.GetTask(i.task.ID)
		if err != nil {
			m.message = fmt.Sprintf("⚠️  Error: %v", err)
			return m, nil
		}

		// Toggle completion
		task.Completed = !task.Completed
		if task.Completed {
			now := time.Now()
			task.CompletedAt = &now
			m.message = fmt.Sprintf("✅ Completed: %s", task.Description)
		} else {
			task.CompletedAt = nil
			m.message = fmt.Sprintf("⬜ Reopened: %s", task.Description)
		}

		// Update task
		m.taskManager.UpdateTask(*task)

		// Update list
		items := make([]list.Item, len(m.taskManager.Tasks))
		for i, t := range m.taskManager.Tasks {
			items[i] = taskItem{task: t}
		}
		m.list.SetItems(items)
	}

	return m, nil
}

func (m model) deleteTask() (tea.Model, tea.Cmd) {
	if i, ok := m.list.SelectedItem().(taskItem); ok {
		description := i.task.Description

		// Delete task
		if err := m.taskManager.DeleteTask(i.task.ID); err != nil {
			m.message = fmt.Sprintf("⚠️  Error: %v", err)
			return m, nil
		}

		// Update list
		items := make([]list.Item, len(m.taskManager.Tasks))
		for i, t := range m.taskManager.Tasks {
			items[i] = taskItem{task: t}
		}
		m.list.SetItems(items)

		m.message = fmt.Sprintf("🗑️  Deleted: %s", description)
	}

	return m, nil
}

func (m model) View() string {
	if m.quitting {
		return "Thanks for using taskman! 👋\n"
	}

	var view string

	if m.mode == modeAdd {
		view = m.viewAddMode()
	} else if m.mode == modeAssign {
		view = m.viewAssignMode()
	} else if m.mode == modeNotes {
		view = m.viewNotesMode()
	} else {
		view = m.list.View()
	}

	// Add status bar
	statusBar := m.buildStatusBar()
	view += "\n" + statusBar

	// Add message if any
	if m.message != "" {
		view += "\n" + m.message
	}

	return view
}

func (m model) viewAddMode() string {
	return fmt.Sprintf(
		"\n  %s\n\n  %s\n\n  %s",
		titleStyle.Render("Add New Task"),
		m.textInput.View(),
		helpStyle.Render("enter: add • esc: cancel"),
	)
}

func (m model) viewAssignMode() string {
	return fmt.Sprintf(
		"\n  %s\n\n  %s\n\n  %s",
		titleStyle.Render("Assign Task"),
		m.textInput.View(),
		helpStyle.Render("enter: assign • esc: cancel"),
	)
}

func (m model) viewNotesMode() string {
	return fmt.Sprintf(
		"\n  %s\n\n  %s\n\n  %s",
		titleStyle.Render("Edit Notes"),
		m.textInput.View(),
		helpStyle.Render("enter: save • esc: cancel"),
	)
}

func (m model) buildStatusBar() string {
	pending := len(m.taskManager.GetPendingTasks())
	completed := len(m.taskManager.GetCompletedTasks())
	total := len(m.taskManager.Tasks)

	stats := fmt.Sprintf(" 📊 Total: %d | ⬜ Pending: %d | ✅ Completed: %d ", total, pending, completed)
	help := " [a]dd • [A]ssign • [n]otes • [space] toggle • [d]elete • [q]uit "

	leftPart := statusBarStyle.Render(stats)
	rightPart := statusBarStyle.Render(help)

	// Calculate spacing
	spacingWidth := m.width - lipgloss.Width(leftPart) - lipgloss.Width(rightPart)
	if spacingWidth < 0 {
		spacingWidth = 0
	}
	spacing := strings.Repeat(" ", spacingWidth)

	return statusBarStyle.Render(leftPart + spacing + rightPart)
}
