package task

// NewHandler creates and returns a new Handler instance
func NewHandler() *Handler {
	return newHandler()
}

// NewRepository creates and returns a new Repository instance
func NewRepository() Repository {
	return newRepository()
}
