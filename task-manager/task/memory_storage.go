package task

import "sync"

type MemoryStorage struct {
	mu    sync.Mutex
	data  TaskManagerData
	saved bool
}

var _ Storage = (*MemoryStorage)(nil)

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{}
}

func (s *MemoryStorage) Save(data TaskManagerData) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data = TaskManagerData{
		Tasks:  copyTasks(data.Tasks),
		NextID: data.NextID,
	}
	s.saved = true
	return nil
}

func (s *MemoryStorage) Load() (TaskManagerData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.saved {
		return TaskManagerData{}, ErrNoSavedData
	}
	return TaskManagerData{
		Tasks:  copyTasks(s.data.Tasks),
		NextID: s.data.NextID,
	}, nil
}
