# Quick Start Guide

## Build the Application

```bash
# Navigate to the project directory
cd task-manager-cli

# Install dependencies and build
go mod tidy
go build -o taskman

# Verify installation
./taskman --help
```

## Basic Commands

### 1. Add Tasks

```bash
# Add with default priority (medium)
./taskman add "Buy groceries"

# Add with specific priority
./taskman add "Urgent meeting" --priority high
./taskman add "Read book" -p low

# Add and assign
./taskman add "Prepare demo" -p medium --assignee alice
```

### 2. List Tasks

```bash
# Show pending tasks
./taskman list

# Show all tasks (including completed)
./taskman list --all

# Filter by priority
./taskman list --priority high --all
```

### 3. Complete Tasks

```bash
# Mark task as complete (use ID from list command)
./taskman complete 1
```

### 4. Delete Tasks

```bash
# Delete a task (use ID from list command)
./taskman delete 2
```

### 5. Assign Tasks

```bash
# Assign an existing task to a user
./taskman assign 2 bob
```

### 5. Interactive Dashboard

```bash
# Launch full-screen TUI
./taskman dash

# Navigation:
# - Use arrow keys or j/k to navigate
# - Press SPACE to toggle completion
# - Press 'd' to delete
# - Press 'a' to add new task
# - Press 'q' to quit
```

## Configuration Examples

### Using Environment Variables

```bash
# Set custom storage location
export TASKMAN_STORAGE_FILE=~/my-tasks/tasks.json

# Set default priority
export TASKMAN_TASK_DEFAULT_PRIORITY=high

# Use the configured settings
./taskman add "Task with high priority"
```

### Using Config File

Create `~/.taskman.yaml`:

```yaml
storage:
  file: ~/.taskman/tasks.json

task:
  default_priority: medium

display:
  show_emoji: true
  date_format: "2006-01-02"
```

### Using Custom Config File

```bash
./taskman --config /path/to/custom.yaml add "Task"
```

## Example Workflow

```bash
# 1. Add some tasks
./taskman add "Write report" -p high
./taskman add "Call client" -p medium
./taskman add "Read emails" -p low

# 2. View your tasks
./taskman list

# 3. Complete a task
./taskman complete 1

# 4. View all tasks including completed
./taskman list --all

# 5. Launch interactive dashboard for better visualization
./taskman dash

# 6. Delete a task
./taskman delete 3
```

## Data Location

Tasks are stored in: `~/.taskman/tasks.json`

View your raw task data:
```bash
cat ~/.taskman/tasks.json
```

## Installation for System-Wide Use

```bash
# Copy to system path
sudo cp taskman /usr/local/bin/

# Now use from anywhere
cd ~
taskman list
```

## Troubleshooting

### "No tasks found" but tasks exist

Rebuild the application:
```bash
go build -o taskman
```

### Permission denied

Make the binary executable:
```bash
chmod +x taskman
```

### Can't find tasks file

Check the storage location:
```bash
ls -la ~/.taskman/
```

Create directory if needed:
```bash
mkdir -p ~/.taskman
```

## Pro Tips

1. **Tab Completion**: Generate shell completion for bash/zsh:
   ```bash
   ./taskman completion bash > /etc/bash_completion.d/taskman
   ./taskman completion zsh > ~/.zsh/completion/_taskman
   ```

2. **Aliases**: Add to your `.bashrc` or `.zshrc`:
   ```bash
   alias t='taskman'
   alias ta='taskman add'
   alias tl='taskman list'
   alias td='taskman dash'
   ```

3. **Quick Add**: Create a function for faster task entry:
   ```bash
   function tadd() {
       taskman add "$*" -p high
   }
   ```

## Next Steps

- Explore the [README.md](README.md) for detailed documentation
- Review the source code to learn about Cobra, Viper, and Bubble Tea
- Customize the config file for your preferences
- Try the interactive dashboard (`./taskman dash`)
