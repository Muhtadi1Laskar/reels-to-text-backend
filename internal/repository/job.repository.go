package repository

import (
	"context"
	"fmt"
	"reels-to-text/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateJob(
	ctx context.Context,
	pool *pgxpool.Pool,
	reelURL string,
) (
	model.JobModel,
	error,
) {
	var job model.JobModel

	query := `
		INSERT INTO processing_jobs (reel_url, status)
		VALUES($1, 'pending')
		RETURNING job_id, reel_url, status, created_at;
	`

	err := pool.QueryRow(
		ctx,
		query,
		reelURL,
	).Scan(
		&job.JobID,
		&job.ReelURL,
		&job.Status,
		&job.CreatedAt,
	)
	if err != nil {
		return model.JobModel{}, fmt.Errorf(
			"failed to create processing job: %w",
			err,
		)
	}

	return job, nil
}

func UpdateJobStatus(
	ctx context.Context,
	pool *pgxpool.Pool,
	jobID string,
	status string,
	errorMessage *string,
) error {
	query := `
		UPDATE processing_jobs
		SET 
			status = $1,
			error_message = $2,
			completed_at = CASE
				WHEN $1::VARCHAR IN ('completed', 'failed') THEN NOW()
				ELSE NULL
			END
		WHERE job_id = $3
	`
	result, err := pool.Exec(
        ctx,
        query,
        status,
        errorMessage,
        jobID,
    )
	if err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("job not found: %s", jobID)
	}

	return nil
}


func UpdateGithubID(
	ctx context.Context,
	pool *pgxpool.Pool,
	githubWorkflowID int64,
	jobID string,
) error {
	query := `
		UPDATE processing_jobs
		SET 
			github_run_id  = $1
		WHERE job_id = $2;
	`
	result, err := pool.Exec(
        ctx,
        query,
		githubWorkflowID,
		jobID,
    )
	if err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("job not found: %s", jobID)
	}

	return nil
}


func GetJobByID (
	ctx context.Context,
	pool *pgxpool.Pool,
	jobID string,
) (
	model.JobModel,
	error,
) {
	query := `
		SELECT *
		FROM processing_jobs
		WHERE job_id = $1;
	`

	rows, err := pool.Query(ctx, query, jobID)
	if err != nil {
		return model.JobModel{}, fmt.Errorf("failed to retrive row: %w", err)
	}
	defer rows.Close()

	job, err := pgx.CollectExactlyOneRow(
		rows,
		pgx.RowToStructByName[model.JobModel],
	)
	if err != nil {
		return model.JobModel{}, fmt.Errorf("failed to retrive job: %v", err)
	}

	return job, nil
}