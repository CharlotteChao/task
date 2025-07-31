package task

import (
	"errors"
)

type Repository interface {
	CreateTask(name string, status int) (*Task, error)
	GetTaskByID(id int) (*Task, error)
	ListTask() []*Task
	UpdateTask(task *Task) (*Task, error)
	DeleteTaskByID(id int) error
}

type repository struct {
}

func newRepository() Repository {
	return &repository{}
}

// CreateTask creates a new task and returns the created task with ID
func (r *repository) CreateTask(name string, status int) (*Task, error) {
	return nil, errors.New("not implemented")
}

// GetTaskByID retrieves a task by its ID
func (r *repository) GetTaskByID(id int) (*Task, error) {
	return nil, errors.New("not implemented")
}

// ListTask retrieves all tasks
func (r *repository) ListTask() []*Task {
	return nil
}

// UpdateTask updates an existing task
func (r *repository) UpdateTask(task *Task) (*Task, error) {
	return nil, errors.New("not implemented")
}

// DeleteTaskByID deletes a task by its ID
func (r *repository) DeleteTaskByID(id int) error {
	return errors.New("not implemented")
}
