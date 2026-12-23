package task

import (
	"errors"
	"fmt"
	"math"
	"sync"
)

type TaskManager struct {
	mu      sync.RWMutex
	tasks   []Task
	nextID  int
	storage Storage
}

func NewTaskManager(storage Storage) *TaskManager {
	return &TaskManager{
		tasks:   []Task{},
		nextID:  1,
		storage: storage,
	}
}

// AddTask validates before touching shared state.
func (m *TaskManager) AddTask(title, description, priority string) (Task, error) {
	if err := validateTitle(title); err != nil {
		return Task{}, err
	}
	if err := validatePriority(priority); err != nil {
		return Task{}, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.nextID < 1 || m.nextID == math.MaxInt {
		return Task{}, errors.New("task ID counter is invalid or exhausted")
	}

	t := Task{
		ID: m.nextID, Title: title, Description: description,
		Completed: false, Priority: priority,
	}
	m.tasks = append(m.tasks, t)
	m.nextID++
	return t, nil
}

// Tasks returns a copy, not the manager's internal slice.
func (m *TaskManager) Tasks() []Task {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return copyTasks(m.tasks)
}

func (m *TaskManager) ListTasks() {
	tasks := m.Tasks()
	if len(tasks) == 0 {
		fmt.Println("No task has been added yet")
		return
	}
	for _, t := range tasks {
		fmt.Printf("ID: %d\nTitle: %s\nDescription: %s\nCompleted: %t\nPriority: %s\n--------------------\n",
			t.ID, t.Title, t.Description, t.Completed, t.Priority)
	}
}

// findIndexLocked is private. The caller must already hold m.mu.
func (m *TaskManager) findIndexLocked(id int) int {
	for i := range m.tasks {
		if m.tasks[i].ID == id {
			return i
		}
	}
	return -1
}

// FindTask retains the earlier signature, but now returns a pointer to a COPY.
// Otherwise the caller could mutate shared state after the lock was released.
func (m *TaskManager) FindTask(id int) *Task {
	m.mu.RLock()
	defer m.mu.RUnlock()
	i := m.findIndexLocked(id)
	if i < 0 {
		return nil
	}
	t := m.tasks[i]
	return &t
}

func (m *TaskManager) CompleteTask(id int) error {
	return m.setCompleted(id, true)
}

func (m *TaskManager) UncompleteTask(id int) error {
	return m.setCompleted(id, false)
}

func (m *TaskManager) setCompleted(id int, completed bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.findIndexLocked(id)
	if i < 0 {
		return fmt.Errorf("task with ID %d not found", id)
	}
	m.tasks[i].Completed = completed
	return nil
}

func (m *TaskManager) UpdateTask(id int, title, description, priority string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	i := m.findIndexLocked(id)
	if i < 0 {
		return fmt.Errorf("task with ID %d not found", id)
	}
	if err := validateTitle(title); err != nil {
		return err
	}
	if err := validatePriority(priority); err != nil {
		return err
	}
	m.tasks[i].Title = title
	m.tasks[i].Description = description
	m.tasks[i].Priority = priority
	return nil
}

func (m *TaskManager) DeleteTask(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.findIndexLocked(id)
	if i < 0 {
		return fmt.Errorf("task with ID %d not found", id)
	}
	m.tasks = append(m.tasks[:i], m.tasks[i+1:]...)
	// Remove the now-unused last element's references.
	clear(m.tasks[len(m.tasks) : len(m.tasks)+1])
	return nil
}

func (m *TaskManager) DeleteCompletedTasks() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	remaining := m.tasks[:0]
	for _, t := range m.tasks {
		if !t.Completed {
			remaining = append(remaining, t)
		}
	}
	count := len(m.tasks) - len(remaining)
	clear(m.tasks[len(remaining):])
	m.tasks = remaining
	return count
}

func (m *TaskManager) FilterTasksByPriority(priority string) []Task {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var result []Task
	for _, t := range m.tasks {
		if t.Priority == priority {
			result = append(result, t)
		}
	}
	return result
}

// Stats reads all three counts under a single lock.
func (m *TaskManager) Stats() (total, completed, pending int) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	total = len(m.tasks)
	for _, t := range m.tasks {
		if t.Completed {
			completed++
		}
	}
	pending = total - completed
	return
}

func (m *TaskManager) CountTasks() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.tasks)
}

func (m *TaskManager) CountCompletedTasks() int {
	_, completed, _ := m.Stats()
	return completed
}

func (m *TaskManager) CountPendingTasks() int {
	_, _, pending := m.Stats()
	return pending
}

func (m *TaskManager) SaveTasks() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.storage == nil {
		return errors.New("no storage configured")
	}
	return m.storage.Save(TaskManagerData{
		Tasks: copyTasks(m.tasks), NextID: m.nextID,
	})
}

func (m *TaskManager) LoadTasks() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.storage == nil {
		return errors.New("no storage configured")
	}
	data, err := m.storage.Load()
	if err != nil {
		return err
	}
	// Valid JSON can still contain invalid application data.
	if err := validateLoadedData(data); err != nil {
		return fmt.Errorf("invalid saved data: %w", err)
	}
	m.tasks = copyTasks(data.Tasks)
	m.nextID = data.NextID
	return nil
}

func validateLoadedData(data TaskManagerData) error {
	if data.NextID < 1 {
		return errors.New("next_id must be positive")
	}
	seen := make(map[int]bool)
	for _, t := range data.Tasks {
		if t.ID < 1 || t.ID >= data.NextID {
			return fmt.Errorf("task ID %d must be positive and below next_id", t.ID)
		}
		if seen[t.ID] {
			return fmt.Errorf("duplicate task ID %d", t.ID)
		}
		seen[t.ID] = true
		if err := validateTitle(t.Title); err != nil {
			return fmt.Errorf("task %d: %w", t.ID, err)
		}
		if err := validatePriority(t.Priority); err != nil {
			return fmt.Errorf("task %d: %w", t.ID, err)
		}
	}
	return nil
}
