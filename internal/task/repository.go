//go:generate mockgen -source=repository.go -destination=repository_mock.go -package=task
package task

import (
	"errors"

	"charlotte/task/internal/mysql"

	"gorm.io/gorm"
)

// Error constants
var (
	ErrTaskNotFound  = errors.New("task not found")
	ErrInvalidTaskID = errors.New("task ID is required for update")
)

type Repository interface {
	CreateTask(req CreateTaskRequest) (*Task, error)
	ListTask() []*Task
	UpdateTask(id int, req UpdateTaskRequest) (*Task, error)
	DeleteTaskByID(id int) error
}

type repository struct {
	db *gorm.DB
}

func newRepository() Repository {
	return &repository{
		db: mysql.NewDB(),
	}
}

// CreateTask creates a new task and returns the created task with ID
func (r *repository) CreateTask(req CreateTaskRequest) (*Task, error) {
	task := &Task{
		Name:   req.Name,
		Status: *req.Status,
	}

	if err := r.db.Create(task).Error; err != nil {
		return nil, err
	}

	return task, nil
}

// ListTask retrieves all tasks
func (r *repository) ListTask() []*Task {
	var tasks []*Task

	r.db.Find(&tasks)

	return tasks
}

// UpdateTask updates an existing task
func (r *repository) UpdateTask(id int, req UpdateTaskRequest) (*Task, error) {
	if id == 0 {
		return nil, ErrInvalidTaskID
	}

	// Check if task exists
	var task Task
	if err := r.db.Where("id = ?", id).First(&task).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	// Update the task
	task.Name = req.Name
	task.Status = *req.Status
	if err := r.db.Save(&task).Error; err != nil {
		return nil, err
	}

	return &task, nil
}

// DeleteTaskByID deletes a task by its ID
func (r *repository) DeleteTaskByID(id int) error {
	// Check if task exists
	var task Task
	if err := r.db.Where("id = ?", id).First(&task).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrTaskNotFound
		}
		return err
	}

	// Delete the task
	if err := r.db.Delete(&task).Error; err != nil {
		return err
	}

	return nil
}
