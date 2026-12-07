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

func main() {
	AddTask("Learn Go", "Practice structs and slices", PriorityHigh)

	AddTask("Read a book", "Read 20 pages", PriorityLow)

	lastTask := AddTask("Build a project", "Yam", PriorityMedium)

	ListTasks()
	fmt.Println(lastTask)

	numOfTask := CountTasks()
	fmt.Println("number of task:", numOfTask)
}
