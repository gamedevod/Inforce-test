package models

import "errors"

// Domain errors
var (
	ErrInvalidUserID    = errors.New("invalid user ID")
	ErrInvalidAction    = errors.New("invalid action")
	ErrInvalidTimestamp = errors.New("invalid timestamp")
	ErrEventNotFound    = errors.New("event not found")
	ErrDatabaseError    = errors.New("database error")
)

// ErrorResponse represents an API error response
type ErrorResponse struct {
	Error   string            `json:"error"`
	Code    string            `json:"code"`
	Details map[string]string `json:"details,omitempty"`
}

// NewErrorResponse creates a new error response
func NewErrorResponse(err error, code string, details map[string]string) *ErrorResponse {
	return &ErrorResponse{
		Error:   err.Error(),
		Code:    code,
		Details: details,
	}
}