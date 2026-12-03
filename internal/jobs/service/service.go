package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/Esa006/taskflow-engine/internal/jobs/domain"
)

// Repository defines the persistence contract required by Service.
type Repository interface {
	Create(ctx context.Context, job domain.Job) (domain.Job, error)
	GetByID(ctx context.Context, id string) (domain.Job, error)
}

// Service handles job creation, lookup, and validation.
type Service struct {
	repo Repository
	now  func() time.Time
}

// New constructs a job Service backed by repo.
func New(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  time.Now,
	}
}

// CreateJob validates input, applies defaults, persists the job, and returns it.
func (s *Service) CreateJob(ctx context.Context, input domain.CreateJobInput) (domain.Job, error) {
	if err := domain.ValidateCreateJobInput(input); err != nil {
		return domain.Job{}, err
	}

	maxAttempts := input.MaxAttempts
	if maxAttempts == 0 {
		maxAttempts = domain.DefaultMaxAttempts
	}

	id, err := newJobID()
	if err != nil {
		return domain.Job{}, fmt.Errorf("generate job id: %w", err)
	}

	now := s.now().UTC()
	job := domain.Job{
		ID:          id,
		Type:        strings.TrimSpace(input.Type),
		Payload:     bytes.Clone(bytes.TrimSpace(input.Payload)),
		Status:      domain.StatusPending,
		Attempts:    0,
		MaxAttempts: maxAttempts,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if s.repo != nil {
		return s.repo.Create(ctx, job)
	}
	return job, nil
}

// GetJob retrieves a job by ID.
func (s *Service) GetJob(ctx context.Context, id string) (domain.Job, error) {
	if s.repo == nil {
		return domain.Job{}, domain.ErrJobNotFound
	}
	return s.repo.GetByID(ctx, strings.TrimSpace(id))
}

func newJobID() (string, error) {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return "job_" + hex.EncodeToString(b[:]), nil
}
