package expo

import (
	"fmt"
	"strings"
)

// APIError represents an error response from the Expo push notification API.
// Use errors.As to extract it from returned errors.
type APIError struct {
	StatusCode int
	Message    string
	Errors     []APIErrorDetail
}

// APIErrorDetail is a single error entry within an API error response.
type APIErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error returns a human-readable description of the API error.
func (e *APIError) Error() string {
	if len(e.Errors) == 0 {
		return fmt.Sprintf("expo api error (%d): %s", e.StatusCode, e.Message)
	}
	msgs := make([]string, len(e.Errors))
	for i, detail := range e.Errors {
		msgs[i] = detail.Message
	}
	return fmt.Sprintf("expo api error (%d): %s", e.StatusCode, strings.Join(msgs, "; "))
}
