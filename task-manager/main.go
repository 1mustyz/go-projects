package main

import "fmt"

type Task struct {
	ID          int
	Title       string
	Description string
	Completed   bool
	Priority    string
}

const (
	PriorityLow    = "LOW"
	PriorityMedium = "MEDIUM"
	PriorityHigh   = "HIGH"
)

// This variable keeps tracks of task ID as we keep creating new once
var nextID = 1

// List of task using slice
var tasks []Task

// function to add new task
func AddTask(title, description, priority string) Task {

	task := Task{
		ID:          nextID,
		Title:       title,
		Description: description,
		Completed:   false,
		Priority:    priority,
	}

	// Add a new task
	tasks = append(tasks, task)

	// Increment task ID
	nextID++

	return task
}

// List task
func ListTasks() {

	if len(tasks) == 0 {
		fmt.Println("No task has been added yet")
		return
	}

	for _, task := range tasks {
		fmt.Println("ID:", task.ID)
		fmt.Println("Title:", task.Title)
		fmt.Println("Description:", task.Description)
		fmt.Println("Completed:", task.Completed)
		fmt.Println("Priority:", task.Priority)
		fmt.Println("--------------------")
	}

}

func CountTasks() int {
	return len(tasks)
}

func FindTask(id int) *Task {

	for i := range tasks {
		if tasks[i].ID == id {
			return &tasks[i]
		}
	}

	return nil

}

func CompleteTask(id int) bool {
	task := FindTask(id)
	if task == nil {
		return false
	}
	task.Completed = true

	return true
}

func UncompleteTask(id int) bool {
	task := FindTask(id)
	if task == nil {
		return false
	}
	task.Completed = false

	return true
}

func CountCompletedTasks() int {
	count := 0

	for _, task := range tasks {
		if task.Completed {
			count++
		}
	}

	return count
}

func CountPendingTasks() int {
	count := 0

	for _, task := range tasks {
		if !task.Completed {
			count++
		}
	}

	return count
}

func UpdateTask(id int, title, description, priority string) bool {
	task := FindTask(id)
	if task == nil {
		return false
	}

	task.Title = title
	task.Description = description
	task.Priority = priority

	return true
}

func DeleteTask(id int) bool {

	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			return true
		}
	}

	return false
}

func DeleteCompletedTask() int {
	remaining := tasks[:0] // empty, but reuses the same array

	for _, task := range tasks {
		if !task.Completed {
			remaining = append(remaining, task)
		}
	}

	count := len(tasks) - len(remaining)
	tasks = remaining

	return count
}

func FilterTasksByPriority(priority string) []Task {
	var filter []Task

	for _, task := range tasks {
		if task.Priority == priority {
			filter = append(filter, task)
		}
	}

	return filter
}

func main() {
	AddTask("Learn Go", "Practice structs and slices", PriorityHigh)

	AddTask("Read a book", "Read 20 pages", PriorityLow)

	AddTask("Build a project", "Yam", PriorityMedium)

	numOfTask := CountTasks()
	fmt.Println("number of task:", numOfTask)

	task := FindTask(2)

	if task != nil {
		fmt.Println(task.Title)
	} else {
		fmt.Println("Task not found")
	}

	CompleteTask(2)
	CompleteTask(3)

	completeTaskCount := CountCompletedTasks()
	pendingTask := CountPendingTasks()

	fmt.Println("Completed Task:", completeTaskCount)
	fmt.Println("Pending Task:", pendingTask)

	UpdateTask(
		2,
		"Read Go documentation",
		"Study slice manipulation",
		PriorityHigh,
	)

	filter := FilterTasksByPriority(PriorityMedium)
	fmt.Println("Filtered Task:", filter)

	ListTasks()

}
