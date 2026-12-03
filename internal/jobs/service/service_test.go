package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Esa006/taskflow-engine/internal/jobs/domain"
)

type memoryRepo struct {
	jobs map[string]domain.Job
}

func newMemoryRepo() *memoryRepo {
	return &memoryRepo{jobs: make(map[string]domain.Job)}
}

func (m *memoryRepo) Create(_ context.Context, job domain.Job) (domain.Job, error) {
	m.jobs[job.ID] = job
	return job, nil
}

func (m *memoryRepo) GetByID(_ context.Context, id string) (domain.Job, error) {
	job, ok := m.jobs[id]
	if !ok {
		return domain.Job{}, domain.ErrJobNotFound
	}
	return job, nil
}

func TestCreateAndGetJob(t *testing.T) {
	fixedTime := time.Date(2026, 12, 3, 7, 0, 0, 0, time.UTC)
	svc := &Service{
		repo: newMemoryRepo(),
		now:  func() time.Time { return fixedTime },
	}

	job, err := svc.CreateJob(context.Background(), domain.CreateJobInput{
		Type:    "  email.send  ",
		Payload: json.RawMessage(`{"to":"a@b.com"}`),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.HasPrefix(job.ID, "job_") {
		t.Fatalf("expected job_ prefix, got %q", job.ID)
	}
	if job.Type != "email.send" {
		t.Fatalf("expected trimmed type email.send, got %q", job.Type)
	}
	if job.Status != domain.StatusPending {
		t.Fatalf("expected status %q, got %q", domain.StatusPending, job.Status)
	}
	if job.MaxAttempts != domain.DefaultMaxAttempts {
		t.Fatalf("expected default max attempts %d, got %d", domain.DefaultMaxAttempts, job.MaxAttempts)
	}
	if !job.CreatedAt.Equal(fixedTime) {
		t.Fatalf("expected CreatedAt %v, got %v", fixedTime, job.CreatedAt)
	}

	fetched, err := svc.GetJob(context.Background(), job.ID)
	if err != nil {
		t.Fatalf("unexpected GetJob error: %v", err)
	}
	if fetched.ID != job.ID {
		t.Fatalf("expected ID %q, got %q", job.ID, fetched.ID)
	}
}

func TestCreateJobValidationError(t *testing.T) {
	svc := New(newMemoryRepo())
	_, err := svc.CreateJob(context.Background(), domain.CreateJobInput{})
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
}

func TestGetJobNotFound(t *testing.T) {
	svc := New(newMemoryRepo())
	_, err := svc.GetJob(context.Background(), "job_missing")
	if !errors.Is(err, domain.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound, got %v", err)
	}
}
