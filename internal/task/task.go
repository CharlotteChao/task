package task

import "sync"

var (
	onceHandler sync.Once
	handler     *Handler

	onceRepo sync.Once
	repo     Repository
)

func NewHandler() *Handler {
	onceHandler.Do(func() {
		handler = newHandler()
	})
	return handler
}

// NewRepository creates and returns a new Repository instance
func NewRepository() Repository {
	onceRepo.Do(func() {
		repo = newRepository()
	})
	return repo
}
