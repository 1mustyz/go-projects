package task

import "errors"

type MemoryStorage struct {
	data  TaskManagerData
	saved bool
}

var _ Storage = (*MemoryStorage)(nil)
var ErrNoSavedData = errors.New("no saved data")

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{}
}

func (s *MemoryStorage) Save(data TaskManagerData) error {

	copiedTasks := make([]Task, len(data.Tasks))

	copy(copiedTasks, data.Tasks)

	s.data = TaskManagerData{
		Tasks:  copiedTasks,
		NextID: data.NextID,
	}
	s.saved = true
	return nil
}

func (s *MemoryStorage) Load() (TaskManagerData, error) {

	if !s.saved {
		return TaskManagerData{}, ErrNoSavedData
	}
	copiedTasks := make([]Task, len(s.data.Tasks))
	copy(copiedTasks, s.data.Tasks)

	data := TaskManagerData{
		Tasks:  copiedTasks,
		NextID: s.data.NextID,
	}

	return data, nil
}
