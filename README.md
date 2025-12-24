# Task Manager CLI

A production-ready task manager CLI built with Go, demonstrating professional software engineering practices using Cobra, Bubble Tea, and Viper.

## 🎯 Features

- **Traditional CLI Commands**: Add, list, complete, and delete tasks
- **Interactive TUI Dashboard**: Full-screen Bubble Tea interface for task management
- **Priority Levels**: High, medium, and low priority tasks with emoji indicators
- **JSON Persistence**: Automatic task storage with beautiful formatting
- **12-Factor Configuration**: Multi-layered config (flags > env vars > config files > defaults)
- **Cross-Platform**: Works on macOS, Linux, and Windows

## 🏗️ Architecture

```
task-manager-cli/
├── main.go                    # Entry point
├── cmd/                       # Cobra commands
│   ├── root.go               # Base command with Viper integration
│   ├── add.go                # Add new tasks
│   ├── list.go               # List/filter tasks
│   ├── complete.go           # Mark tasks complete
│   ├── delete.go             # Delete tasks
│   └── dash.go               # Launch TUI dashboard
├── internal/                  # Private application code
│   ├── models/               # Domain models
│   │   └── task.go           # Task struct with methods
│   ├── storage/              # Persistence layer
│   │   └── storage.go        # JSON storage operations
│   └── config/               # Configuration management
│       └── config.go         # Viper setup with 12-factor pattern
└── ui/                       # User interface
    └── tui.go                # Bubble Tea interactive dashboard
```

## 🚀 Installation

### Prerequisites

- Go 1.21 or later

### Build from Source

```bash
# Clone or navigate to the project directory
cd task-manager-cli

# Install dependencies
go mod tidy

# Build the executable
go build -o taskman

# Optionally, install to system path
sudo mv taskman /usr/local/bin/
```

## 📖 Usage

### Traditional CLI Commands

#### Add a Task

```bash
# Add a task with default priority (medium)
./taskman add "Buy groceries"

# Add a task with specific priority
./taskman add "Finish project report" --priority high
./taskman add "Call dentist" -p low

# Add a task and assign to a team member
./taskman add "Prepare slides" --priority medium --assignee alice
```

#### List Tasks

```bash
# List pending tasks
./taskman list

# List all tasks (including completed)
./taskman list --all

# Filter by priority
./taskman list --priority high
./taskman list -p medium -a
 
# Filter by assignee
./taskman list --assignee alice
```

#### Complete a Task

```bash
# Mark task as complete by ID
./taskman complete 1
```

#### Assign a Task

```bash
# Assign a task to a user
./taskman assign 3 alice
```

#### Delete a Task

```bash
# Delete task by ID
./taskman delete 2
```

### Interactive Dashboard

```bash
# Launch the full-screen TUI dashboard
./taskman dash
```

#### Dashboard Key Bindings

| Key | Action |
|-----|--------|
| `↑` / `k` | Move up |
| `↓` / `j` | Move down |
| `space` | Toggle task completion |
| `d` | Delete selected task |
| `a` | Add new task |
| `A` | Assign selected task |
| `/` | Filter/search tasks |
| `q` / `Ctrl+C` | Quit dashboard |

## ⚙️ Configuration

The application follows the 12-factor app configuration pattern with the following priority order:

1. **Command-line flags** (highest priority)
2. **Environment variables** (prefixed with `TASKMAN_`)
3. **Configuration file** (`~/.taskman.yaml` or `./.taskman.yaml`)
4. **Default values** (lowest priority)

### Configuration File Example

Create a file at `~/.taskman.yaml`:

```yaml
# Task Manager Configuration
storage:
  file: ~/.taskman/tasks.json

task:
  default_priority: medium

display:
  show_emoji: true
  date_format: "2006-01-02"

tui:
  theme: default
```

### Environment Variables

```bash
# Set default priority via environment variable
export TASKMAN_TASK_DEFAULT_PRIORITY=high

# Use custom storage file
export TASKMAN_STORAGE_FILE=/path/to/custom/tasks.json

# Run command with environment override
TASKMAN_TASK_DEFAULT_PRIORITY=low ./taskman add "Low priority task"
```

### Command-Line Flags

```bash
# Use custom config file
./taskman --config /path/to/config.yaml add "Task"

# Override default priority
./taskman add "Important task" --priority high
```

## 💾 Data Storage

Tasks are automatically saved to a JSON file after each command. Default location: `~/.taskman/tasks.json`

Example storage format:

```json
{
  "tasks": [
    {
      "id": 1,
      "description": "Buy groceries",
      "priority": "high",
      "completed": true,
      "created_at": "2025-12-24T10:19:57Z",
      "completed_at": "2025-12-24T10:20:41Z"
    }
  ],
  "next_id": 2
}
```

## 🎨 Task Model

Each task includes:

- **ID**: Auto-incrementing unique identifier
- **Description**: Task description (max 200 characters)
- **Priority**: `high`, `medium`, or `low`
- **Completed**: Boolean completion status
- **CreatedAt**: Timestamp of task creation
- **CompletedAt**: Timestamp when marked complete (optional)
- **DueDate**: Task deadline (future enhancement)
- **Tags**: Task categorization (future enhancement)

## 🛠️ Tech Stack

| Technology | Purpose |
|-----------|---------|
| [Cobra](https://github.com/spf13/cobra) | CLI framework for command structure |
| [Viper](https://github.com/spf13/viper) | Configuration management (12-factor) |
| [Bubble Tea](https://github.com/charmbracelet/bubbletea) | Terminal UI framework |
| [Bubbles](https://github.com/charmbracelet/bubbles) | TUI components (list, input) |
| [Lipgloss](https://github.com/charmbracelet/lipgloss) | Terminal styling |

## 📚 Learning Objectives

This project demonstrates:

1. **Professional CLI Development**: Cobra command structure with proper error handling
2. **Configuration Management**: Viper's 12-factor app pattern with multiple config sources
3. **Data Persistence**: JSON file storage with atomic operations
4. **Interactive TUIs**: Bubble Tea framework with custom components
5. **Go Best Practices**: Package structure, error handling, separation of concerns
6. **Testability**: Layered architecture allowing unit testing of each component

## 🔍 Code Highlights

### PersistentPreRunE/PostRun Pattern

The root command uses Cobra's lifecycle hooks for automatic load/save:

```go
PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
    // Setup config and load tasks before any command
    config.SetupConfig(cfgFile)
    taskManager, _ = storage.LoadTasks(config.GetStorageFile())
    return nil
}

PersistentPostRun: func(cmd *cobra.Command, args []string) {
    // Save tasks after any command
    storage.SaveTasks(taskManager)
}
```

### Bubble Tea Model Pattern

The TUI implements the Elm architecture (Model-Update-View):

```go
type model struct {
    list        list.Model
    taskManager *storage.TaskManager
    // ... other state
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd)
func (m model) View() string
```

## 🚧 Future Enhancements

- [x] Due dates with reminders (CLI overdue filter)
- [x] Task tags and categories
- [ ] Task search and advanced filtering
- [x] Export tasks to CSV/Markdown
- [x] Task notes (add/view/clear via CLI and TUI)
- [ ] Recurring tasks
- [ ] Task dependencies
- [ ] Multiple task lists/projects
- [ ] Cloud sync capabilities

## 📄 License

Apache 2.0 License

## 👨‍💻 Author

Built as a learning project to master professional Go CLI development patterns.

## 🙏 Acknowledgments

- [Cobra](https://cobra.dev/) - Powerful CLI framework
- [Charm](https://charm.sh/) - Beautiful terminal interfaces
- [Viper](https://github.com/spf13/viper) - Configuration made easy
