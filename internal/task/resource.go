package task

type Request struct {
	ID int `uri:"id" binding:"required"`
}

type Task struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Status int    `json:"status"`
}
