package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Task struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
	Priority    string `json:"priority"`
}

type TaskManager struct {
	tasks  []Task
	nextID int
}

// Purpose of this struct is for exported fields
type TaskManagerData struct {
	Tasks  []Task `json:"tasks"`
	NextID int    `json:"next_id"`
}

const (
	PriorityLow    = "LOW"
	PriorityMedium = "MEDIUM"
	PriorityHigh   = "HIGH"
)

// function to add new task
func (m *TaskManager) AddTask(title, description, priority string) (Task, error) {

	if err := ValidateTitle(title); err != nil {
		return Task{}, err
	}

	if err := ValidatePriority(priority); err != nil {
		return Task{}, err
	}

	task := Task{
		ID:          m.nextID,
		Title:       title,
		Description: description,
		Completed:   false,
		Priority:    priority,
	}

	// Add a new task
	m.tasks = append(m.tasks, task)

	// Increment task ID
	m.nextID++

	return task, nil
}

// List task
func (m *TaskManager) ListTasks() {

	if len(m.tasks) == 0 {
		fmt.Println("No task has been added yet")
		return
	}

	for _, task := range m.tasks {
		fmt.Println("ID:", task.ID)
		fmt.Println("Title:", task.Title)
		fmt.Println("Description:", task.Description)
		fmt.Println("Completed:", task.Completed)
		fmt.Println("Priority:", task.Priority)
		fmt.Println("--------------------")
	}

}

func (m *TaskManager) CountTasks() int {
	return len(m.tasks)
}

// (m *TaskManager) is a pointer receiver
// Pointer receiver receives the address
// Value receiver makes a copy

func (m *TaskManager) FindTask(id int) *Task {

	for i := range m.tasks {
		if m.tasks[i].ID == id {
			return &m.tasks[i]
		}
	}

	return nil

}

func (m *TaskManager) CompleteTask(id int) error {
	task := m.FindTask(id)
	if task == nil {
		return fmt.Errorf("task with ID %d not found", id)
	}
	task.Completed = true

	return nil
}

func (m *TaskManager) UncompleteTask(id int) error {
	task := m.FindTask(id)
	if task == nil {
		return fmt.Errorf("task with ID %d not found", id)
	}
	task.Completed = false

	return nil
}

func (m *TaskManager) CountCompletedTasks() int {
	count := 0

	for _, task := range m.tasks {
		if task.Completed {
			count++
		}
	}

	return count
}

func (m *TaskManager) CountPendingTasks() int {
	return m.CountTasks() - m.CountCompletedTasks()

}

func (m *TaskManager) UpdateTask(id int, title, description, priority string) error {
	task := m.FindTask(id)

	if task == nil {
		return fmt.Errorf("task with ID %d not found", id)
	}

	if err := ValidateTitle(title); err != nil {
		return err
	}

	if err := ValidatePriority(priority); err != nil {
		return err
	}

	task.Title = title
	task.Description = description
	task.Priority = priority

	return nil
}

func (m *TaskManager) DeleteTask(id int) error {

	for i, task := range m.tasks {
		if task.ID == id {
			m.tasks = append(m.tasks[:i], m.tasks[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("task with ID %d not found", id)
}

func (m *TaskManager) DeleteCompletedTasks() int {
	remaining := m.tasks[:0] // empty, but reuses the same array

	for _, task := range m.tasks {
		if !task.Completed {
			remaining = append(remaining, task)
		}
	}

	count := len(m.tasks) - len(remaining)
	m.tasks = remaining

	return count
}

func (m *TaskManager) FilterTasksByPriority(priority string) []Task {
	var filter []Task

	for _, task := range m.tasks {
		if task.Priority == priority {
			filter = append(filter, task)
		}
	}

	return filter
}

func ValidateTitle(title string) error {
	str := strings.TrimSpace(title)

	if len(str) == 0 {
		return errors.New("Title cannot be empty")
	}

	return nil
}

func ValidatePriority(priority string) error {
	if priority != PriorityHigh && priority != PriorityMedium && priority != PriorityLow {
		return errors.New("invalid priority")
	}

	return nil
}

func (m *TaskManager) SaveTasks(filename string) error {

	dataToSave := TaskManagerData{
		Tasks:  m.tasks,
		NextID: m.nextID,
	}

	data, err := json.MarshalIndent(dataToSave, "", " ")

	if err != nil {
		return fmt.Errorf("failed to serialize tasks: %w", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to save tasks: %w", err)
	}

	return nil
}

func (m *TaskManager) LoadTasks(filename string) error {
	rawData, err := os.ReadFile(filename)

	if err != nil {
		return fmt.Errorf("failed to read tasks file: %w", err)
	}

	var data TaskManagerData

	if err := json.Unmarshal(rawData, &data); err != nil {
		return fmt.Errorf("failed to decode tasks: %w", err)
	}

	m.tasks = data.Tasks
	m.nextID = data.NextID

	return nil
}

func NewTaskManager() *TaskManager {
	return &TaskManager{
		tasks:  []Task{},
		nextID: 1,
	}
}

func main() {

	manager := NewTaskManager()

	_, err := manager.AddTask(
		"Learn Go",
		"Practice JSON serialization",
		PriorityHigh,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	_, err = manager.AddTask(
		"Read a book",
		"Read 20 pages",
		PriorityLow,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	_, err = manager.AddTask(
		"Learn Docker",
		"Practice containers",
		PriorityMedium,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	if err := manager.CompleteTask(1); err != nil {
		fmt.Println(err)
		return
	}

	// Delete task 3 to test ID persistence.
	if err := manager.DeleteTask(3); err != nil {
		fmt.Println(err)
		return
	}

	// Save tasks to disk.
	if err := manager.SaveTasks("tasks.json"); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Tasks saved successfully")

	// Create a completely new manager.
	restored := NewTaskManager()

	fmt.Println("Before loading:", restored.CountTasks())

	// Restore tasks from disk.
	if err := restored.LoadTasks("tasks.json"); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Tasks loaded successfully")
	fmt.Println("After loading:", restored.CountTasks())
	fmt.Println("Completed:", restored.CountCompletedTasks())
	fmt.Println("Pending:", restored.CountPendingTasks())

	restored.ListTasks()

	// Verify that nextID was restored correctly.
	task, err := restored.AddTask(
		"Learn testing",
		"Write unit tests",
		PriorityHigh,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("New task ID:", task.ID)

}
