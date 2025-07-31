package server

import (
	"context"
	"net/http"
	"time"

	"charlotte/task/internal/task"

	"github.com/gin-gonic/gin"
)

type Server struct {
	srv  *http.Server
	port string
}

func New(port string) *Server {
	return &Server{
		port: port,
	}
}

func (s *Server) Start() error {
	s.srv = &http.Server{
		Addr:         ":" + s.port,
		Handler:      newRouter(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	return s.srv.ListenAndServe()
}

func (s *Server) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.srv.Shutdown(ctx)
}

func newRouter() *gin.Engine {
	router := gin.New()

	// Initialize task handler
	h := task.NewHandler()

	// Root route
	router.GET("/health", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello, server!")
	})

	// API v1 group
	v1 := router.Group("/api/v1")
	{
		v1.GET("/tasks", h.ListTask)
		v1.POST("/tasks", h.CreateTask)
		v1.PUT("/tasks/:id", h.UpdateTask)
		v1.DELETE("/tasks/:id", h.DeleteTask)
	}

	return router
}
