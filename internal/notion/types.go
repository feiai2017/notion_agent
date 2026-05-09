package notion

import (
	"errors"
	"fmt"
)

var ErrNotionNotConfigured = errors.New("notion is not configured")

type APIError struct {
	StatusCode int
	Body       string
}

func (e APIError) Error() string {
	return fmt.Sprintf("notion api error: status=%d body=%s", e.StatusCode, e.Body)
}

type QueryDatabaseRequest struct {
	Filter map[string]any `json:"filter,omitempty"`
}

type QueryDatabaseResponse struct {
	Results []map[string]any `json:"results"`
	Raw     map[string]any   `json:"raw,omitempty"`
}

type CreatePageRequest struct {
	Parent     map[string]any   `json:"parent"`
	Properties map[string]any   `json:"properties"`
	Children   []map[string]any `json:"children,omitempty"`
}

type UpdatePageRequest struct {
	Properties map[string]any `json:"properties"`
}
