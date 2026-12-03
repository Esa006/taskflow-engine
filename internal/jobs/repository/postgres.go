package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Esa006/taskflow-engine/internal/jobs/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository stores and retrieves jobs in PostgreSQL.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgres constructs a PostgresRepository backed by pool.
func NewPostgres(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

// Create inserts a new job row and returns the persisted record.
func (r *PostgresRepository) Create(ctx context.Context, job domain.Job) (domain.Job, error) {
	const query = `
		INSERT INTO jobs (id, type, payload, status, attempts, max_attempts, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, type, payload, status, attempts, max_attempts, created_at, updated_at
	`

	var created domain.Job
	err := r.pool.QueryRow(
		ctx,
		query,
		job.ID,
		job.Type,
		job.Payload,
		string(job.Status),
		job.Attempts,
		job.MaxAttempts,
		job.CreatedAt,
		job.UpdatedAt,
	).Scan(
		&created.ID,
		&created.Type,
		&created.Payload,
		&created.Status,
		&created.Attempts,
		&created.MaxAttempts,
		&created.CreatedAt,
		&created.UpdatedAt,
	)
	if err != nil {
		return domain.Job{}, fmt.Errorf("insert job: %w", err)
	}

	return created, nil
}

// GetByID fetches a single job by its ID, returning domain.ErrJobNotFound if absent.
func (r *PostgresRepository) GetByID(ctx context.Context, id string) (domain.Job, error) {
	const query = `
		SELECT id, type, payload, status, attempts, max_attempts, created_at, updated_at
		FROM jobs
		WHERE id = $1
	`

	var job domain.Job
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&job.ID,
		&job.Type,
		&job.Payload,
		&job.Status,
		&job.Attempts,
		&job.MaxAttempts,
		&job.CreatedAt,
		&job.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Job{}, domain.ErrJobNotFound
		}
		return domain.Job{}, fmt.Errorf("get job by id: %w", err)
	}

	return job, nil
}

