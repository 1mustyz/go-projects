package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"task-manager/task"
)

func TestParseTaskID(t *testing.T) {
	tests := []struct {
		input string
		want  int
		ok    bool
	}{
		{"5", 5, true}, {"0", 0, false}, {"-1", 0, false},
		{"hello", 0, false}, {"2.5", 0, false}, {"", 0, false},
		{"999999999999999999999999999", 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			id, err := ParseTaskID(tc.input)
			if id != tc.want || (err == nil) != tc.ok {
				t.Errorf("ParseTaskID(%q) = (%d, %v), want (%d, success=%t)",
					tc.input, id, err, tc.want, tc.ok)
			}
		})
	}
}

func TestParseCommand(t *testing.T) {
	command, args, err := ParseCommand([]string{"task-manager", "add", "--title", "Learn Go"})
	if err != nil || command != "add" || !reflect.DeepEqual(args, []string{"--title", "Learn Go"}) {
		t.Fatalf("unexpected parse: %s, %v, %v", command, args, err)
	}
	command, _, err = ParseCommand([]string{"task-manager"})
	if err != nil || command != "help" {
		t.Fatalf("no command should show help: %s, %v", command, err)
	}
}

func TestCLICommands(t *testing.T) {
	storage := task.NewMemoryStorage()
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"empty list", []string{"list"}, "No tasks found"},
		{"add", []string{"add", "--title", "Learn Go", "--description", "Practice"}, "Created task 1"},
		{"add 2", []string{"add", "--priority", "high", "--title", "Read"}, "Created task 2"},
		{"find", []string{"find", "--id", "1"}, "Priority: MEDIUM"},
		{"update", []string{"update", "--id", "1", "--description", ""}, "Updated task 1"},
		{"complete", []string{"complete", "--id", "1"}, "Completed task 1"},
		{"uncomplete", []string{"uncomplete", "--id", "1"}, "Marked pending task 1"},
		{"batch", []string{"complete-many", "--ids", "1,2", "--workers", "2"}, "Successful: 2; failed: 0"},
		{"stats", []string{"stats"}, "Completed: 2"},
		{"filter", []string{"filter", "--priority", "HIGH"}, "Title: Read"},
		{"clear", []string{"clear-completed"}, "Deleted completed tasks: 2"},
		{"preserve IDs", []string{"add", "--title", "Next"}, "Created task 3"},
		{"delete", []string{"delete", "--id", "3"}, "Deleted task 3"},
		{"help", []string{"help"}, "Task Manager CLI"},
		{"command help", []string{"add", "--help"}, "-title"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Each command gets a fresh manager, just like restarting the CLI.
			var out bytes.Buffer
			c := New(task.NewTaskManager(storage), &out)
			err := c.Run(append([]string{"task-manager"}, tc.args...))
			if err != nil || !strings.Contains(out.String(), tc.want) {
				t.Fatalf("run = %v; output %q; want %q", err, out.String(), tc.want)
			}
			if tc.name == "update" {
				data, err := storage.Load()
				if err != nil || data.Tasks[0].Title != "Learn Go" || data.Tasks[0].Description != "" {
					t.Fatalf("partial update did not preserve/clear fields: %+v, %v", data, err)
				}
			}
		})
	}
}

func TestCLIInvalidCommands(t *testing.T) {
	tests := [][]string{
		{"unknown"}, {"list", "extra"}, {"stats", "1"}, {"help", "1"},
		{"add"}, {"add", "--title", "A", "--priority", "URGENT"},
		{"add", "--title", "A", "--unknown"}, {"add", "--title"},
		{"complete", "--id", "0"}, {"complete", "--id", "abc"},
		{"delete"}, {"find", "--id", "99"},
		{"update", "--id", "1"}, {"filter", "--priority", "WRONG"},
		{"complete-many", "--ids", "1,abc"}, {"complete-many", "--ids", "1", "--workers", "0"},
	}
	for _, args := range tests {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			storage := task.NewMemoryStorage()
			var out bytes.Buffer
			c := New(task.NewTaskManager(storage), &out)
			if err := c.Run(append([]string{"task-manager"}, args...)); err == nil {
				t.Fatal("expected error")
			}
			if _, err := storage.Load(); err == nil {
				t.Fatal("invalid/read-only command wrote to storage")
			}
		})
	}
}

func TestCLIJSONPersistenceAndCorruption(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "tasks.json")
	var out bytes.Buffer
	run := func(args ...string) error {
		c := New(task.NewTaskManager(task.NewJSONStorage(filename)), &out)
		return c.Run(append([]string{"task-manager"}, args...))
	}
	if err := run("add", "--title", "Persist me"); err != nil {
		t.Fatal(err)
	}
	if err := run("complete", "--id", "1"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := run("list"); err != nil || !strings.Contains(out.String(), "Completed: true") {
		t.Fatalf("persisted state not shown: %v, %s", err, out.String())
	}
	bad := []byte("{bad JSON")
	if err := os.WriteFile(filename, bad, 0600); err != nil {
		t.Fatal(err)
	}
	if err := run("add", "--title", "Do not overwrite"); err == nil {
		t.Fatal("corrupt file should block mutation")
	}
	after, err := os.ReadFile(filename)
	if err != nil || !bytes.Equal(after, bad) {
		t.Fatal("failed load overwrote existing file")
	}
	if err := run("help"); err != nil {
		t.Fatal("help should not load a corrupt file")
	}
}

func TestBatchPartialSuccess(t *testing.T) {
	store := task.NewMemoryStorage()
	var out bytes.Buffer
	run := func(args ...string) error {
		return New(task.NewTaskManager(store), &out).Run(append([]string{"task-manager"}, args...))
	}
	if err := run("add", "--title", "A"); err != nil {
		t.Fatal(err)
	}
	if err := run("complete-many", "--ids", "1,99"); err == nil {
		t.Fatal("expected partial failure")
	}
	saved, err := store.Load()
	if err != nil || !saved.Tasks[0].Completed {
		t.Fatal("successful batch operation was not persisted")
	}
	if !strings.Contains(out.String(), "Successful: 1; failed: 1") {
		t.Fatal("missing partial result summary")
	}
}
