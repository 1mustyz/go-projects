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

	ListTasks()

}
