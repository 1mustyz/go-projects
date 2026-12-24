package task

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestStorageRoundTrip(t *testing.T) {
	storages := []struct {
		name  string
		store Storage
	}{
		{"memory", NewMemoryStorage()},
		{"json", NewJSONStorage(filepath.Join(t.TempDir(), "tasks.json"))},
	}
	for _, tc := range storages {
		t.Run(tc.name, func(t *testing.T) {
			m := NewTaskManager(tc.store)
			mustAdd(t, m, "A", PriorityHigh)
			mustAdd(t, m, "B", PriorityLow)
			mustAdd(t, m, "C", PriorityMedium)
			if err := m.CompleteTask(1); err != nil {
				t.Fatal(err)
			}
			if err := m.DeleteTask(3); err != nil {
				t.Fatal(err)
			}
			if err := m.SaveTasks(); err != nil {
				t.Fatal(err)
			}
			restored := NewTaskManager(tc.store)
			if err := restored.LoadTasks(); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(m.Tasks(), restored.Tasks()) {
				t.Fatal("loaded tasks differ from saved tasks")
			}
			if id := mustAdd(t, restored, "D", PriorityHigh).ID; id != 4 {
				t.Errorf("restored next ID = %d, want 4", id)
			}
		})
	}
}

func TestMemorySnapshots(t *testing.T) {
	s := NewMemoryStorage()
	if _, err := s.Load(); !errors.Is(err, ErrNoSavedData) {
		t.Fatalf("want sentinel error, got %v", err)
	}
	m := NewTaskManager(s)
	mustAdd(t, m, "A", PriorityHigh)
	if err := m.SaveTasks(); err != nil {
		t.Fatal(err)
	}
	if err := m.CompleteTask(1); err != nil {
		t.Fatal(err)
	}
	restored := NewTaskManager(s)
	if err := restored.LoadTasks(); err != nil {
		t.Fatal(err)
	}
	if restored.CountCompletedTasks() != 0 {
		t.Fatal("unsaved original change leaked into storage")
	}
	if err := restored.CompleteTask(1); err != nil {
		t.Fatal(err)
	}
	again := NewTaskManager(s)
	if err := again.LoadTasks(); err != nil {
		t.Fatal(err)
	}
	if again.CountCompletedTasks() != 0 {
		t.Fatal("unsaved restored change leaked into storage")
	}
	// Also exercise the storage without a manager.
	data := TaskManagerData{Tasks: []Task{{ID: 1, Title: "Original"}}, NextID: 2}
	if err := s.Save(data); err != nil {
		t.Fatal(err)
	}
	data.Tasks[0].Title = "Changed caller"
	first, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	first.Tasks[0].Title = "Changed loaded copy"
	second, err := s.Load()
	if err != nil || second.Tasks[0].Title != "Original" {
		t.Fatalf("storage alias: %+v, %v", second, err)
	}
}

func TestLoadErrorsPreserveState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	m := NewTaskManager(NewJSONStorage(path))
	mustAdd(t, m, "Existing", PriorityHigh)
	if err := m.LoadTasks(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing file: %v", err)
	}
	for _, raw := range []string{
		"{bad JSON",
		`{"tasks":[],"next_id":0}`,
		`{"tasks":[{"id":1,"title":"A","priority":"LOW"},{"id":1,"title":"B","priority":"LOW"}],"next_id":2}`,
		`{"tasks":[{"id":2,"title":"A","priority":"LOW"}],"next_id":2}`,
		`{"tasks":[{"id":1,"title":" ","priority":"LOW"}],"next_id":2}`,
		`{"tasks":[{"id":1,"title":"A","priority":"INVALID"}],"next_id":2}`,
	} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if err := m.LoadTasks(); err == nil {
			t.Errorf("expected error for %s", raw)
		}
		if got := m.FindTask(1); m.CountTasks() != 1 || got == nil || got.Title != "Existing" {
			t.Fatal("failed load changed manager state")
		}
	}
	if id := mustAdd(t, m, "Next", PriorityLow).ID; id != 2 {
		t.Errorf("failed load changed nextID: %d", id)
	}
}

func TestJSONSaveFailure(t *testing.T) {
	s := NewJSONStorage(filepath.Join(t.TempDir(), "missing-directory", "tasks.json"))
	if err := s.Save(TaskManagerData{NextID: 1}); err == nil {
		t.Fatal("save should fail when parent directory does not exist")
	}
}

func TestSaveEmptyAndOverwrite(t *testing.T) {
	s := NewJSONStorage(filepath.Join(t.TempDir(), "tasks.json"))
	m := NewTaskManager(s)
	mustAdd(t, m, "A", PriorityLow)
	if err := m.SaveTasks(); err != nil {
		t.Fatal(err)
	}
	if err := m.DeleteTask(1); err != nil {
		t.Fatal(err)
	}
	if err := m.SaveTasks(); err != nil {
		t.Fatal(err)
	}
	newManager := NewTaskManager(s)
	if err := newManager.LoadTasks(); err != nil {
		t.Fatal(err)
	}
	if newManager.CountTasks() != 0 || mustAdd(t, newManager, "B", PriorityHigh).ID != 2 {
		t.Fatal("overwriting an empty snapshot did not preserve state")
	}
}
