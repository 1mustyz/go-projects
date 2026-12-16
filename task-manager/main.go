package main

import (
	"fmt"

	"task-manager/task"
)

func testStorage(name string, storage task.Storage) {
	fmt.Println("\nTesting:", name)

	manager := task.NewTaskManager(storage)

	_, err := manager.AddTask(
		"Learn Go",
		"Practice dependency injection",
		task.PriorityHigh,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	_, err = manager.AddTask(
		"Learn testing",
		"Practice storage interfaces",
		task.PriorityMedium,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	if err := manager.CompleteTask(1); err != nil {
		fmt.Println(err)
		return
	}

	if err := manager.SaveTasks(); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Tasks saved successfully")

	restored := task.NewTaskManager(storage)

	if err := restored.LoadTasks(); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Restored tasks:", restored.CountTasks())
	fmt.Println("Completed:", restored.CountCompletedTasks())
	fmt.Println("Pending:", restored.CountPendingTasks())

	newTask, err := restored.AddTask(
		"Build CLI",
		"Prepare for Stage 8",
		task.PriorityLow,
	)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("New task ID:", newTask.ID)
}

func main() {
	jsonStorage := task.NewJSONStorage("test_tasks.json")
	memoryStorage := task.NewMemoryStorage()

	testStorage("JSON Storage", jsonStorage)
	testStorage("Memory Storage", memoryStorage)
}
