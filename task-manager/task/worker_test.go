package task

import (
	"fmt"
	"sync"
	"testing"
)

func TestConcurrentCompletion(t *testing.T) {
	m := NewTaskManager(NewMemoryStorage())
	for i := 0; i < 5; i++ {
		mustAdd(t, m, fmt.Sprintf("Task %d", i), PriorityMedium)
	}
	ids := []int{3, 99, 1, 5, 3}
	results, err := m.CompleteTasksConcurrently(ids, 3)
	if err != nil || len(results) != len(ids) {
		t.Fatalf("batch: %+v, %v", results, err)
	}
	for i, result := range results {
		if result.ID != ids[i] || (result.Err != nil) != (ids[i] == 99) {
			t.Errorf("unexpected result at %d: %+v", i, result)
		}
	}
	if m.CountCompletedTasks() != 3 {
		t.Error("expected three distinct tasks completed")
	}
	if _, err := m.CompleteTasksConcurrently([]int{1, 0}, 3); err == nil {
		t.Error("invalid ID should reject the batch")
	}
	if _, err := m.CompleteTasksConcurrently([]int{1}, 0); err == nil {
		t.Error("invalid worker count should reject batch")
	}
	if results, err := m.CompleteTasksConcurrently(nil, 2); err != nil || len(results) != 0 {
		t.Errorf("empty jobs: %v, %v", results, err)
	}
}

func TestConcurrentAddsAndReads(t *testing.T) {
	m := NewTaskManager(NewMemoryStorage())
	const n = 100
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			created, err := m.AddTask(fmt.Sprintf("Task %d", i), "", PriorityHigh)
			if err != nil {
				errs <- err
				return
			}
			_ = m.Tasks()
			_ = m.CountTasks()
			_ = m.FindTask(created.ID)
			if err := m.CompleteTask(created.ID); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	total, done, pending := m.Stats()
	if total != n || done != n || pending != 0 {
		t.Errorf("unexpected stats: %d, %d, %d", total, done, pending)
	}
	seen := make(map[int]bool)
	for _, task := range m.Tasks() {
		if task.ID < 1 || task.ID > n || seen[task.ID] {
			t.Errorf("invalid or duplicate ID %d", task.ID)
		}
		seen[task.ID] = true
	}
	if id := mustAdd(t, m, "After concurrent adds", PriorityLow).ID; id != n+1 {
		t.Errorf("next ID = %d, want %d", id, n+1)
	}
}

func TestConcurrentMemorySavesAndLoads(t *testing.T) {
	s := NewMemoryStorage()
	if err := s.Save(TaskManagerData{Tasks: []Task{{ID: 1, Title: "Task"}}, NextID: 2}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if err := s.Save(TaskManagerData{Tasks: []Task{{ID: 1, Title: "Task"}}, NextID: 2}); err != nil {
				t.Error(err)
			}
		}()
		go func() {
			defer wg.Done()
			d, err := s.Load()
			if err != nil || len(d.Tasks) != 1 || d.NextID != 2 {
				t.Errorf("invalid snapshot: %+v, %v", d, err)
			}
		}()
	}
	wg.Wait()
}
