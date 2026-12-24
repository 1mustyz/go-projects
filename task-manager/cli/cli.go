package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"task-manager/task"
)

type CommandHandler func(args []string) error

type CLI struct {
	manager *task.TaskManager
	out     io.Writer
}

func New(manager *task.TaskManager, out io.Writer) *CLI {
	return &CLI{manager: manager, out: out}
}

// Run executes a single command. CLI calls are intended to be sequential.
func (c *CLI) Run(args []string) error {
	command, arguments, err := ParseCommand(args)
	if err != nil {
		return err
	}
	err = c.ExecuteCommand(command, arguments)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	return err
}

func (c *CLI) ExecuteCommand(command string, args []string) error {
	// These are METHOD VALUES: each one remembers its receiver c.
	handlers := map[string]CommandHandler{
		"add":             c.HandleAdd,
		"list":            c.HandleList,
		"find":            c.HandleFind,
		"complete":        c.HandleComplete,
		"uncomplete":      c.HandleUncomplete,
		"update":          c.HandleUpdate,
		"delete":          c.HandleDelete,
		"filter":          c.HandleFilter,
		"stats":           c.HandleStats,
		"clear-completed": c.HandleClearCompleted,
		"complete-many":   c.HandleCompleteMany,
		"help":            c.HandleHelp,
	}

	handler, exists := handlers[command]
	if !exists {
		return fmt.Errorf("unknown command %q (use help)", command)
	}
	return handler(args)
}

// load starts fresh only when no saved data exists. Any other error
// stops the command so that corrupt data isn't accidentally overwritten.
func (c *CLI) load() error {
	err := c.manager.LoadTasks()
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, task.ErrNoSavedData) {
		// Normally a CLI program has a fresh manager per invocation.
		// A missing store leaves the in-memory manager unchanged.
		return nil
	}
	return err
}

// save is called only after a successful mutation, before printing success.
func (c *CLI) save() error {
	if err := c.manager.SaveTasks(); err != nil {
		return fmt.Errorf("could not persist changes: %w", err)
	}
	return nil
}

func (c *CLI) printTask(t task.Task) {
	fmt.Fprintf(c.out, "ID: %d\nTitle: %s\nDescription: %s\nCompleted: %t\nPriority: %s\n--------------------\n",
		t.ID, t.Title, t.Description, t.Completed, t.Priority)
}

func (c *CLI) printTasks(tasks []task.Task) {
	if len(tasks) == 0 {
		fmt.Fprintln(c.out, "No tasks found")
		return
	}
	for _, t := range tasks {
		c.printTask(t)
	}
}
