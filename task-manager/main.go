package main

import (
	"fmt"

	"task-manager/task"
)

func main() {

	manager := task.NewTaskManager()

	newTask, err := manager.AddTask(
		"Learn Go packages",
		"Organize the task manager",
		task.PriorityHigh,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Created task:", newTask.Title)

	manager.ListTasks()

	if err := manager.SaveTasks("tasks.json"); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Tasks saved successfully")

}
