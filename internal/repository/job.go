package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/bayunuriman14/order-service/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type JobRepository struct {
	pool *pgxpool.Pool
}

func NewJobRepository(pool *pgxpool.Pool) *JobRepository {
	return &JobRepository{pool: pool}
}

func (r *JobRepository) Create(ctx context.Context, jobType string) (*model.Job, error) {
	var j model.Job
	err := r.pool.QueryRow(ctx, `
		INSERT INTO jobs (type, status, progress_percent, total_rows, processed_rows)
		VALUES ($1, $2, 0, 0, 0)
		RETURNING id, type, status, progress_percent, total_rows, processed_rows, csv_path, error_message, created_at, updated_at, completed_at
	`, jobType, string(model.JobPending)).Scan(
		&j.ID, &j.Type, &j.Status, &j.ProgressPercent, &j.TotalRows, &j.ProcessedRows,
		&j.CSVDownloadPath, &j.ErrorMessage, &j.CreatedAt, &j.UpdatedAt, &j.CompletedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create job: %w", err)
	}
	return &j, nil
}

func (r *JobRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Job, error) {
	var j model.Job
	err := r.pool.QueryRow(ctx, `
		SELECT id, type, status, progress_percent, total_rows, processed_rows, csv_path, error_message, created_at, updated_at, completed_at
		FROM jobs WHERE id = $1
	`, id).Scan(
		&j.ID, &j.Type, &j.Status, &j.ProgressPercent, &j.TotalRows, &j.ProcessedRows,
		&j.CSVDownloadPath, &j.ErrorMessage, &j.CreatedAt, &j.UpdatedAt, &j.CompletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &j, nil
}

func (r *JobRepository) MarkRunning(ctx context.Context, id uuid.UUID, totalRows int64) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE jobs
		SET status = $2, total_rows = $3, progress_percent = 0, processed_rows = 0, updated_at = now()
		WHERE id = $1
	`, id, string(model.JobRunning), totalRows)
	return err
}

func (r *JobRepository) UpdateProgress(ctx context.Context, id uuid.UUID, processed int64, total int64) error {
	pct := int(0)
	if total > 0 {
		pct = int(processed * 100 / total)
		if pct > 100 {
			pct = 100
		}
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE jobs
		SET processed_rows = $2, progress_percent = $3, updated_at = now()
		WHERE id = $1
	`, id, processed, pct)
	return err
}

func (r *JobRepository) MarkCompleted(ctx context.Context, id uuid.UUID, csvPath string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE jobs
		SET status = $2, progress_percent = 100, csv_path = $3, completed_at = now(), updated_at = now()
		WHERE id = $1
	`, id, string(model.JobCompleted), csvPath)
	return err
}

func (r *JobRepository) MarkFailed(ctx context.Context, id uuid.UUID, msg string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE jobs
		SET status = $2, error_message = $3, completed_at = now(), updated_at = now()
		WHERE id = $1
	`, id, string(model.JobFailed), msg)
	return err
}

func (r *JobRepository) MarkCancelled(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE jobs
		SET status = $2, completed_at = now(), updated_at = now()
		WHERE id = $1 AND status = $3
	`, id, string(model.JobCancelled), string(model.JobRunning))
	return err
}
