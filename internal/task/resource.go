package task

// Status represents the status of a task
type Status int

const (
	StatusIncomplete Status = 0
	StatusCompleted  Status = 1
)

type Request struct {
	ID int `uri:"id" binding:"required"`
}
type CreateTaskRequest struct {
	Name   string  `json:"name" binding:"required"`
	Status *Status `json:"status" binding:"required,oneof=0 1"`
}

type UpdateTaskRequest struct {
	Name   string  `json:"name" binding:"required"`
	Status *Status `json:"status" binding:"required,oneof=0 1"`
}

type Task struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Status Status `json:"status"`
}
