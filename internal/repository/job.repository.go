package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateJob(
	ctx context.Context,
	pool *pgxpool.Pool,
	reelURL string,
	status string,
	error_message string,
) error {
	query := `
		INSERT INTO processing_jobs (
			reel_url,
			status,
			error_message,
		)
		VALUES($1, $2, $3)
	`

	_, err := pool.Exec(ctx, query, reelURL, status, error_message)
	if err != nil {
		return fmt.Errorf("failed to insert data inside the table")
	}

	return nil
}