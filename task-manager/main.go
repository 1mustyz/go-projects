package main

import (
	"errors"
	"fmt"
	"os"

	"task-manager/task"
)

func main() {
	// Create a storage object.
	var storage task.Storage = task.NewJSONStorage("tasks.json")

	// Create sample data.
	data := task.TaskManagerData{
		Tasks: []task.Task{
			{
				ID:          1,
				Title:       "Learn Go interfaces",
				Description: "Practice abstraction",
				Completed:   true,
				Priority:    task.PriorityHigh,
			},
			{
				ID:          2,
				Title:       "Learn dependency injection",
				Description: "Prepare for Stage 7C",
				Completed:   false,
				Priority:    task.PriorityMedium,
			},
		},
		NextID: 3,
	}

	// Save data.
	if err := storage.Save(data); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Data saved successfully")

	// Load data.
	restored, err := storage.Load()

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Data loaded successfully")
	fmt.Println("Total tasks:", len(restored.Tasks))
	fmt.Println("Next ID:", restored.NextID)

	for _, t := range restored.Tasks {
		fmt.Println("ID:", t.ID)
		fmt.Println("Title:", t.Title)
		fmt.Println("Completed:", t.Completed)
		fmt.Println("--------------------")
	}

	// Test a missing file.
	missingStorage := task.NewJSONStorage("nonexistent.json")

	_, err = missingStorage.Load()

	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("Missing file correctly detected")
	}
}
