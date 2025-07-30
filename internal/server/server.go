package server

import (
	"context"
	"net/http"
	"time"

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

	// Root route
	router.GET("/health", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello, server!")
	})

	return router
}
