package clean

import "fmt"

type Handler struct {
	name string
}

func New(name string) *Handler {
	return &Handler{name: name}
}

func (h *Handler) Process(input string) (string, error) {
	if input == "" {
		return "", fmt.Errorf("input cannot be empty")
	}
	return fmt.Sprintf("[%s] %s", h.name, input), nil
}
