package domain

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestValidateCreateJobInput(t *testing.T) {
	tests := []struct {
		name       string
		input      CreateJobInput
		wantFields []string
	}{
		{
			name: "valid input with defaults",
			input: CreateJobInput{
				Type:    "email.send",
				Payload: json.RawMessage(`{"to":"user@example.com"}`),
			},
		},
		{
			name: "valid input with max attempts",
			input: CreateJobInput{
				Type:        "video:transcode_v2",
				Payload:     json.RawMessage(`{"id":123}`),
				MaxAttempts: 5,
			},
		},
		{
			name: "missing type and payload",
			input: CreateJobInput{
				Type: "   ",
			},
			wantFields: []string{"type", "payload"},
		},
		{
			name: "invalid type characters",
			input: CreateJobInput{
				Type:    "send email!",
				Payload: json.RawMessage(`{"ok":true}`),
			},
			wantFields: []string{"type"},
		},
		{
			name: "type too long",
			input: CreateJobInput{
				Type:    strings.Repeat("a", MaxTypeLength+1),
				Payload: json.RawMessage(`{"ok":true}`),
			},
			wantFields: []string{"type"},
		},
		{
			name: "null payload",
			input: CreateJobInput{
				Type:    "email.send",
				Payload: json.RawMessage(`null`),
			},
			wantFields: []string{"payload"},
		},
		{
			name: "non-object payload",
			input: CreateJobInput{
				Type:    "email.send",
				Payload: json.RawMessage(`["a","b"]`),
			},
			wantFields: []string{"payload"},
		},
		{
			name: "negative and excessive max attempts",
			input: CreateJobInput{
				Type:        "email.send",
				Payload:     json.RawMessage(`{}`),
				MaxAttempts: -1,
			},
			wantFields: []string{"max_attempts"},
		},
		{
			name: "max attempts above limit",
			input: CreateJobInput{
				Type:        "email.send",
				Payload:     json.RawMessage(`{}`),
				MaxAttempts: MaxAllowedAttempts + 1,
			},
			wantFields: []string{"max_attempts"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateCreateJobInput(tc.input)
			if len(tc.wantFields) == 0 {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}

			if !errors.Is(err, ErrValidation) {
				t.Fatalf("expected ErrValidation, got %v", err)
			}

			var valErr *ValidationError
			if !errors.As(err, &valErr) {
				t.Fatalf("expected *ValidationError, got %T", err)
			}

			if len(valErr.Fields) != len(tc.wantFields) {
				t.Fatalf("expected %d field errors (%v), got %v", len(tc.wantFields), tc.wantFields, valErr.Fields)
			}
			for _, field := range tc.wantFields {
				if _, ok := valErr.Fields[field]; !ok {
					t.Fatalf("expected field error for %q, got %v", field, valErr.Fields)
				}
			}
		})
	}
}

