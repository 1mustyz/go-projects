package task

type TaskManagerData struct {
	Tasks  []Task `json:"tasks"`
	NextID int    `json:"next_id"`
}

type Storage interface {
	Save(data TaskManagerData) error
	Load() (TaskManagerData, error)
}
