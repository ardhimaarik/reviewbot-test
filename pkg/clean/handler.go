package clean

import "fmt"

// Handler processes requests cleanly
type Handler struct {
	name string
}

// New creates a new Handler
func New(name string) *Handler {
	return &Handler{name: name}
}

// Process handles a request
func (h *Handler) Process(input string) (string, error) {
	if input == "" {
		return "", fmt.Errorf("input cannot be empty")
	}
	return fmt.Sprintf("[%s] %s", h.name, input), nil
}
