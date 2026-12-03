package domain

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
)

// Status represents the lifecycle state of a job.
type Status string

const (
	StatusPending    Status = "PENDING"
	StatusProcessing Status = "PROCESSING"
	StatusCompleted  Status = "COMPLETED"
	StatusDead       Status = "DEAD"
	StatusCancelled  Status = "CANCELLED"

	DefaultMaxAttempts = 3
	MaxAllowedAttempts = 10
	MaxTypeLength      = 100
)

var (
	// ErrValidation indicates one or more input fields failed validation.
	ErrValidation = errors.New("validation failed")
	// ErrJobNotFound indicates no job exists for the requested ID.
	ErrJobNotFound = errors.New("job not found")
)

// Job represents an asynchronous task persisted in the job queue.
type Job struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"`
	Payload     json.RawMessage `json:"payload"`
	Status      Status          `json:"status"`
	Attempts    int             `json:"attempts"`
	MaxAttempts int             `json:"max_attempts"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// CreateJobInput holds the user-supplied fields for creating a job.
type CreateJobInput struct {
	Type        string          `json:"type"`
	Payload     json.RawMessage `json:"payload"`
	MaxAttempts int             `json:"max_attempts"`
}

// ValidationError collects per-field validation failures.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %d field error(s)", ErrValidation.Error(), len(e.Fields))
}

// Unwrap allows errors.Is(err, ErrValidation) to match ValidationError.
func (e *ValidationError) Unwrap() error {
	return ErrValidation
}

// ValidateCreateJobInput validates fields required to enqueue a job.
func ValidateCreateJobInput(input CreateJobInput) error {
	fields := make(map[string]string)

	jobType := strings.TrimSpace(input.Type)
	if jobType == "" {
		fields["type"] = "type is required"
	} else if len(jobType) > MaxTypeLength {
		fields["type"] = fmt.Sprintf("type must be at most %d characters", MaxTypeLength)
	} else if !isValidJobType(jobType) {
		fields["type"] = "type may only contain letters, numbers, '.', '_', '-', or ':'"
	}

	payload := bytes.TrimSpace(input.Payload)
	if len(payload) == 0 || bytes.Equal(payload, []byte("null")) {
		fields["payload"] = "payload is required"
	} else if !json.Valid(payload) || payload[0] != '{' {
		fields["payload"] = "payload must be a valid JSON object"
	}

	if input.MaxAttempts < 0 || input.MaxAttempts > MaxAllowedAttempts {
		fields["max_attempts"] = fmt.Sprintf("max_attempts must be between 1 and %d", MaxAllowedAttempts)
	}

	if len(fields) > 0 {
		return &ValidationError{Fields: fields}
	}
	return nil
}

func isValidJobType(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			continue
		}
		switch r {
		case '.', '_', '-', ':':
			continue
		default:
			return false
		}
	}
	return true
}
