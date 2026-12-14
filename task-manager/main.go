package main

import (
	"errors"
	"fmt"
	"strings"
)

type Task struct {
	ID          int
	Title       string
	Description string
	Completed   bool
	Priority    string
}

type TaskManager struct {
	tasks  []Task
	nextID int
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
	count := 0

	for _, task := range m.tasks {
		if !task.Completed {
			count++
		}
	}

	return count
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

func (m *TaskManager) DeleteCompletedTask() int {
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

func NewTaskManager() *TaskManager {
	return &TaskManager{
		tasks:  []Task{},
		nextID: 1,
	}
}

func main() {

	personal := NewTaskManager()
	work := NewTaskManager()

	// Add personal tasks
	_, err := personal.AddTask(
		"Learn Go",
		"Practice methods",
		PriorityHigh,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	_, err = personal.AddTask(
		"Read a book",
		"Read 20 pages",
		PriorityLow,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	// Add work tasks
	_, err = work.AddTask(
		"Build an API",
		"Implement endpoints",
		PriorityHigh,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	// Complete a personal task
	if err := personal.CompleteTask(1); err != nil {
		fmt.Println(err)
	}

	fmt.Println("Personal tasks:", personal.CountTasks())
	fmt.Println("Work tasks:", work.CountTasks())

	fmt.Println("Personal completed:", personal.CountCompletedTasks())
	fmt.Println("Work completed:", work.CountCompletedTasks())

	fmt.Println("\nPersonal task manager:")
	personal.ListTasks()

	fmt.Println("\nWork task manager:")
	work.ListTasks()

	// Delete a task from the personal manager
	if err := personal.DeleteTask(1); err != nil {
		fmt.Println(err)
	}

	fmt.Println("\nAfter deletion:")
	fmt.Println("Personal tasks:", personal.CountTasks())
	fmt.Println("Work tasks:", work.CountTasks())

}
