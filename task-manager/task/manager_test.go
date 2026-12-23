package task

import (
	"strings"
	"testing"
)

func mustAdd(t *testing.T, m *TaskManager, title, priority string) Task {
	t.Helper()
	created, err := m.AddTask(title, "Practice Go", priority)
	if err != nil {
		t.Fatalf("AddTask: %v", err)
	}
	return created
}

func TestAddTask(t *testing.T) {
	m := NewTaskManager(NewMemoryStorage())
	first := mustAdd(t, m, "Learn Go", PriorityHigh)
	second := mustAdd(t, m, "Read a book", PriorityLow)
	if first.ID != 1 || second.ID != 2 || first.Completed {
		t.Fatalf("unexpected new tasks: %+v %+v", first, second)
	}
	if got := m.CountTasks(); got != 2 {
		t.Errorf("count = %d, want 2", got)
	}
}

func TestAddValidation(t *testing.T) {
	tests := []struct {
		name, title, priority, wantError string
	}{
		{"empty title", "", PriorityHigh, "title"},
		{"whitespace title", " \t ", PriorityLow, "title"},
		{"invalid priority", "Learn Go", "URGENT", "priority"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := NewTaskManager(NewMemoryStorage())
			_, err := m.AddTask(tc.title, "", tc.priority)
			if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("got error %v, want %q", err, tc.wantError)
			}
			if m.CountTasks() != 0 {
				t.Fatal("invalid task was stored")
			}
			if got := mustAdd(t, m, "Valid", PriorityLow).ID; got != 1 {
				t.Errorf("invalid input consumed an ID: got %d", got)
			}
		})
	}
}

func TestCompleteAndUncomplete(t *testing.T) {
	m := NewTaskManager(NewMemoryStorage())
	task := mustAdd(t, m, "Learn Go", PriorityHigh)
	if err := m.CompleteTask(task.ID); err != nil {
		t.Fatal(err)
	}
	if got := m.CountCompletedTasks(); got != 1 {
		t.Errorf("completed = %d, want 1", got)
	}
	if err := m.UncompleteTask(task.ID); err != nil {
		t.Fatal(err)
	}
	if got := m.CountPendingTasks(); got != 1 {
		t.Errorf("pending = %d, want 1", got)
	}
	if m.FindTask(99) != nil || m.CompleteTask(99) == nil || m.UncompleteTask(99) == nil {
		t.Error("missing task should not be found, completed or uncompleted")
	}
}

func TestUpdateTask(t *testing.T) {
	m := NewTaskManager(NewMemoryStorage())
	original := mustAdd(t, m, "Old title", PriorityLow)
	if err := m.UpdateTask(original.ID, "New title", "New description", "INVALID"); err == nil {
		t.Fatal("expected validation error")
	}
	if got := m.FindTask(original.ID); *got != original {
		t.Fatalf("invalid update changed state: %+v", got)
	}
	if err := m.CompleteTask(original.ID); err != nil {
		t.Fatal(err)
	}
	if err := m.UpdateTask(original.ID, "Updated", "", PriorityMedium); err != nil {
		t.Fatal(err)
	}
	got := m.FindTask(original.ID)
	if got.Title != "Updated" || got.Priority != PriorityMedium || !got.Completed || got.ID != original.ID || got.Description != "" {
		t.Fatalf("unexpected updated task: %+v", got)
	}
}

func TestDeleteAndFilter(t *testing.T) {
	m := NewTaskManager(NewMemoryStorage())
	mustAdd(t, m, "A", PriorityHigh)
	mustAdd(t, m, "B", PriorityLow)
	mustAdd(t, m, "C", PriorityHigh)

	high := m.FilterTasksByPriority(PriorityHigh)
	if len(high) != 2 || high[0].ID != 1 || high[1].ID != 3 {
		t.Fatalf("wrong filter: %+v", high)
	}
	high[0].Title = "Changed copy"
	if m.FindTask(1).Title != "A" {
		t.Fatal("filter exposed internal data")
	}
	if err := m.DeleteTask(2); err != nil {
		t.Fatal(err)
	}
	if m.FindTask(2) != nil || m.CountTasks() != 2 {
		t.Fatal("delete did not remove only task 2")
	}
	if err := m.DeleteTask(99); err == nil {
		t.Error("delete missing ID should fail")
	}
	for _, id := range []int{1, 3} {
		if err := m.CompleteTask(id); err != nil {
			t.Fatal(err)
		}
	}
	if n := m.DeleteCompletedTasks(); n != 2 || m.CountTasks() != 0 {
		t.Fatalf("delete completed count = %d", n)
	}
	if n := m.DeleteCompletedTasks(); n != 0 {
		t.Errorf("empty delete = %d", n)
	}
	if id := mustAdd(t, m, "New task", PriorityLow).ID; id != 4 {
		t.Errorf("new ID = %d, want 4", id)
	}
}

func TestReturnedTasksAreCopies(t *testing.T) {
	m := NewTaskManager(NewMemoryStorage())
	mustAdd(t, m, "Original", PriorityHigh)
	found := m.FindTask(1)
	found.Title = "Mutated"
	all := m.Tasks()
	all[0].Completed = true
	if got := m.FindTask(1); got.Title != "Original" || got.Completed {
		t.Fatal("caller mutated manager through exposed state")
	}
}

func TestIndependentManagers(t *testing.T) {
	a := NewTaskManager(NewMemoryStorage())
	b := NewTaskManager(NewMemoryStorage())
	mustAdd(t, a, "Personal", PriorityHigh)
	mustAdd(t, b, "Work", PriorityLow)
	if err := a.CompleteTask(1); err != nil {
		t.Fatal(err)
	}
	if b.CountCompletedTasks() != 0 || b.FindTask(1).Title != "Work" {
		t.Fatal("managers share state")
	}
}

func TestDeleteCompletedKeepsPendingOrder(t *testing.T) {
	m := NewTaskManager(NewMemoryStorage())
	for _, title := range []string{"A", "B", "C", "D"} {
		mustAdd(t, m, title, PriorityLow)
	}
	for _, id := range []int{1, 3} {
		if err := m.CompleteTask(id); err != nil {
			t.Fatal(err)
		}
	}
	if m.DeleteCompletedTasks() != 2 {
		t.Fatal("wrong removal count")
	}
	got := m.Tasks()
	if len(got) != 2 || got[0].ID != 2 || got[1].ID != 4 {
		t.Fatalf("pending order changed: %+v", got)
	}
}
