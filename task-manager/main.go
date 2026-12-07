package main

import "fmt"

type Task struct {
	ID          int
	Title       string
	Description string
	Completed   bool
	Priority    string
}

// This variable keeps tracks of task ID as we keep creating new once
var nextID int = 1

// List of task using slice
var tasks []Task

// function to add new task
func AddTask(title string, description string, priority string) Task {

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
	} else {

		for _, task := range tasks {
			fmt.Println("ID:", task.ID)
			fmt.Println("Title:", task.Title)
			fmt.Println("Description:", task.Description)
			fmt.Println("Completed:", task.Completed)
			fmt.Println("Priority:", task.Priority)
			fmt.Println("--------------------")
		}

	}

}

func CountTask() int {
	return len(tasks)
}

func main() {
	AddTask("Learn Go", "Practice structs and slices", "LOW")

	AddTask("Read a book", "Read 20 pages", "LOW")

	lastTask := AddTask("Build a project", "Yam", "LOW")

	ListTasks()
	fmt.Println(lastTask)

	numOfTask := CountTask()
	fmt.Println("number of task:", numOfTask)
}
