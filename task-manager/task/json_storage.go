package task

import (
	"encoding/json"
	"fmt"
	"os"
)

type JSONStorage struct {
	filename string
}

// Making sure that JSONStorage implemments the Storage interface
var _ Storage = (*JSONStorage)(nil)

func NewJSONStorage(filename string) *JSONStorage {
	return &JSONStorage{
		filename: filename,
	}
}

func (s *JSONStorage) Save(data TaskManagerData) error {

	dataToSave, err := json.MarshalIndent(data, "", " ")

	if err != nil {
		return fmt.Errorf("failed to serialize tasks: %w", err)
	}

	if err := os.WriteFile(s.filename, dataToSave, 0644); err != nil {
		return fmt.Errorf("failed to save tasks: %w", err)
	}

	return nil
}

func (s *JSONStorage) Load() (TaskManagerData, error) {

	rawData, err := os.ReadFile(s.filename)

	if err != nil {
		return TaskManagerData{}, fmt.Errorf("failed to read tasks file: %w", err)
	}

	var data TaskManagerData

	if err := json.Unmarshal(rawData, &data); err != nil {
		return TaskManagerData{}, fmt.Errorf("failed to decode tasks: %w", err)
	}

	return data, nil
}
