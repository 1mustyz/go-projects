package task

import (
	"encoding/json"
	"fmt"
	"os"
)

type TaskManagerData struct {
	Tasks  []Task `json:"tasks"`
	NextID int    `json:"next_id"`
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
