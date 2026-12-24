package cli

import (
	"errors"
	"flag"
	"fmt"
	"strings"

	"task-manager/task"
)

func (c *CLI) HandleAdd(args []string) error {
	fs := newFlags("add")
	title := fs.String("title", "", "task title (required)")
	description := fs.String("description", "", "task description")
	priority := fs.String("priority", task.PriorityMedium, "LOW, MEDIUM or HIGH")
	if err := c.parseFlags(fs, args); err != nil {
		return err
	}
	if strings.TrimSpace(*title) == "" {
		return errors.New("usage: add --title <title> [--description <text>] [--priority LOW|MEDIUM|HIGH]")
	}
	if err := c.load(); err != nil {
		return err
	}
	created, err := c.manager.AddTask(*title, *description, normalizePriority(*priority))
	if err != nil {
		return err
	}
	if err := c.save(); err != nil {
		return err
	}
	fmt.Fprintf(c.out, "Created task %d: %s\n", created.ID, created.Title)
	return nil
}

func (c *CLI) HandleList(args []string) error {
	if err := c.parseFlags(newFlags("list"), args); err != nil {
		return err
	}
	if err := c.load(); err != nil {
		return err
	}
	c.printTasks(c.manager.Tasks())
	return nil
}

// idFlag is shared by all commands that only require one task ID.
func (c *CLI) idFlag(command string, args []string) (int, error) {
	fs := newFlags(command)
	rawID := fs.String("id", "", "positive task ID (required)")
	if err := c.parseFlags(fs, args); err != nil {
		return 0, err
	}
	return ParseTaskID(*rawID)
}

func (c *CLI) HandleFind(args []string) error {
	id, err := c.idFlag("find", args)
	if err != nil {
		return err
	}
	if err := c.load(); err != nil {
		return err
	}
	t := c.manager.FindTask(id)
	if t == nil {
		return fmt.Errorf("task with ID %d not found", id)
	}
	c.printTask(*t)
	return nil
}

// changeTask shares the repetitive parse/load/mutate/save pattern.
func (c *CLI) changeTask(command string, args []string, change func(int) error, success string) error {
	id, err := c.idFlag(command, args)
	if err != nil {
		return err
	}
	if err := c.load(); err != nil {
		return err
	}
	if err := change(id); err != nil {
		return err
	}
	if err := c.save(); err != nil {
		return err
	}
	fmt.Fprintf(c.out, success+" task %d\n", id)
	return nil
}

func (c *CLI) HandleComplete(args []string) error {
	return c.changeTask("complete", args, c.manager.CompleteTask, "Completed")
}

func (c *CLI) HandleUncomplete(args []string) error {
	return c.changeTask("uncomplete", args, c.manager.UncompleteTask, "Marked pending")
}

func (c *CLI) HandleDelete(args []string) error {
	return c.changeTask("delete", args, c.manager.DeleteTask, "Deleted")
}

func (c *CLI) HandleUpdate(args []string) error {
	fs := newFlags("update")
	rawID := fs.String("id", "", "positive task ID (required)")
	title := fs.String("title", "", "new title")
	description := fs.String("description", "", "new description (may be empty)")
	priority := fs.String("priority", "", "new priority")
	if err := c.parseFlags(fs, args); err != nil {
		return err
	}
	id, err := ParseTaskID(*rawID)
	if err != nil {
		return err
	}

	// Visit reports flags explicitly supplied by the user. This distinguishes
	// an omitted --description from an intentionally empty --description "".
	provided := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		provided[f.Name] = true
	})
	if !provided["title"] && !provided["description"] && !provided["priority"] {
		return errors.New("update requires at least one field to change")
	}
	if err := c.load(); err != nil {
		return err
	}
	t := c.manager.FindTask(id)
	if t == nil {
		return fmt.Errorf("task with ID %d not found", id)
	}
	if provided["title"] {
		t.Title = *title
	}
	if provided["description"] {
		t.Description = *description
	}
	if provided["priority"] {
		t.Priority = normalizePriority(*priority)
	}
	if err := c.manager.UpdateTask(id, t.Title, t.Description, t.Priority); err != nil {
		return err
	}
	if err := c.save(); err != nil {
		return err
	}
	fmt.Fprintf(c.out, "Updated task %d\n", id)
	return nil
}

func (c *CLI) HandleFilter(args []string) error {
	fs := newFlags("filter")
	priority := fs.String("priority", "", "LOW, MEDIUM or HIGH (required)")
	if err := c.parseFlags(fs, args); err != nil {
		return err
	}
	value := normalizePriority(*priority)
	if err := checkPriority(value); err != nil {
		return err
	}
	if err := c.load(); err != nil {
		return err
	}
	c.printTasks(c.manager.FilterTasksByPriority(value))
	return nil
}

func (c *CLI) HandleStats(args []string) error {
	if err := c.parseFlags(newFlags("stats"), args); err != nil {
		return err
	}
	if err := c.load(); err != nil {
		return err
	}
	total, completed, pending := c.manager.Stats()
	fmt.Fprintf(c.out, "Total tasks: %d\nCompleted: %d\nPending: %d\n", total, completed, pending)
	return nil
}

func (c *CLI) HandleClearCompleted(args []string) error {
	if err := c.parseFlags(newFlags("clear-completed"), args); err != nil {
		return err
	}
	if err := c.load(); err != nil {
		return err
	}
	removed := c.manager.DeleteCompletedTasks()
	if removed > 0 {
		if err := c.save(); err != nil {
			return err
		}
	}
	fmt.Fprintf(c.out, "Deleted completed tasks: %d\n", removed)
	return nil
}

func (c *CLI) HandleCompleteMany(args []string) error {
	fs := newFlags("complete-many")
	rawIDs := fs.String("ids", "", "comma-separated positive IDs (required)")
	workers := fs.Int("workers", 2, "maximum number of workers")
	if err := c.parseFlags(fs, args); err != nil {
		return err
	}
	ids, err := parseIDs(*rawIDs)
	if err != nil {
		return err
	}
	if *workers < 1 {
		return errors.New("worker count must be positive")
	}
	if err := c.load(); err != nil {
		return err
	}
	results, err := c.manager.CompleteTasksConcurrently(ids, *workers)
	if err != nil {
		return err
	}
	succeeded := 0
	var failures []error
	for _, result := range results {
		if result.Err == nil {
			succeeded++
		} else {
			failures = append(failures, result.Err)
		}
	}
	// Best effort: save successes even when some requested IDs are missing.
	if succeeded > 0 {
		if err := c.save(); err != nil {
			return err
		}
	}
	for _, result := range results {
		if result.Err == nil {
			fmt.Fprintf(c.out, "Completed task %d\n", result.ID)
		} else {
			fmt.Fprintf(c.out, "Failed task %d: %v\n", result.ID, result.Err)
		}
	}
	fmt.Fprintf(c.out, "Successful: %d; failed: %d\n", succeeded, len(failures))
	if len(failures) > 0 {
		return fmt.Errorf("%d task operation(s) failed", len(failures))
	}
	return nil
}

func (c *CLI) HandleHelp(args []string) error {
	if len(args) != 0 {
		return errors.New("usage: help")
	}
	fmt.Fprintln(c.out, `Task Manager CLI

Usage: task-manager <command> [flags]

  add --title "Learn Go" [--description "Practice"] [--priority MEDIUM]
  list
  find --id 1
  complete --id 1
  uncomplete --id 1
  update --id 1 [--title "New title"] [--description ""] [--priority HIGH]
  delete --id 1
  filter --priority HIGH
  stats
  clear-completed
  complete-many --ids 1,2,3 [--workers 2]
  help

Use <command> --help for command-specific flags.
Tasks are stored in tasks.json in the current working directory.
clear-completed permanently removes completed tasks.
complete-many saves successful operations even if some IDs fail.`)
	return nil
}
