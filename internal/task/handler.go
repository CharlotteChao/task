package task

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	repo Repository
}

func newHandler() *Handler {
	return &Handler{
		repo: NewRepository(),
	}
}

// ListTask handles GET requests to retrieve all tasks (Gin version)
func (h *Handler) ListTask(c *gin.Context) {
	tasks := h.repo.ListTask()
	c.JSON(http.StatusOK, tasks)
}

// CreateTask handles POST requests to create a new task
func (h *Handler) CreateTask(c *gin.Context) {
	var task Task
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	createdTask, err := h.repo.CreateTask(task.Name, task.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createdTask)
}

// UpdateTask handles PUT requests to update an existing task
func (h *Handler) UpdateTask(c *gin.Context) {
	var req Request
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	var task Task
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	task.ID = req.ID
	updatedTask, err := h.repo.UpdateTask(&task)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updatedTask)
}

// DeleteTask handles DELETE requests to delete a task by ID
func (h *Handler) DeleteTask(c *gin.Context) {
	var req Request
	if err := c.ShouldBindUri(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		return
	}

	err := h.repo.DeleteTaskByID(req.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}
