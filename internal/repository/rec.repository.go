package repository

import (
	"context"
	"errors"
	"fmt"
	"reels-to-text/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetAllRec(
	ctx context.Context,
	pool *pgxpool.Pool,
) (
	[]model.AllRecModel,
	error,
) {
	var recommendations []model.AllRecModel

	query := `
		SELECT 
			r.recommendation_id,
			r.video_id,
			r.title,
			r.creator,
			r.category,
			r.status,

			em.thumbnail,
			em.page_count

        FROM recommendations r

        JOIN external_metadata em
            ON r.recommendation_id = em.recommendation_id
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to retrive recommendations: %w", err)
	}
	defer rows.Close()

	recommendations, err = pgx.CollectRows(
		rows,
		pgx.RowToStructByName[model.AllRecModel],
	)
	if err != nil {
		return nil, fmt.Errorf("failed to retrived recommendations: %w", err)
	}

	return recommendations, nil
}

func GetRecByQuery[T any](
	ctx context.Context,
	pool *pgxpool.Pool,
	queryField string,
	data T,
) (
	[]model.AllRecModel,
	error,
) {
	var recommendations []model.AllRecModel

	query := fmt.Sprintf(`
		SELECT DISTINCT ON (
			LOWER(TRIM(r.title)),
			r.category
		)
            r.recommendation_id,
            r.video_id,
            r.title,
			r.creator,
            r.category,
			r.status,

            em.thumbnail,
            em.page_count

        FROM recommendations r

        JOIN external_metadata em
            ON r.recommendation_id = em.recommendation_id
        
        WHERE r.%s = $1
	`, queryField)

	rows, err := pool.Query(ctx, query, data)
	if err != nil {
		return nil, fmt.Errorf("failed to retrive videos: %w", err)
	}
	defer rows.Close()

	recommendations, err = pgx.CollectRows(
		rows,
		pgx.RowToStructByName[model.AllRecModel],
	)
	if err != nil {
		return nil, fmt.Errorf("failed to retrive video: %w", err)
	}

	return recommendations, nil
}

func GetRecDetails(
	ctx context.Context,
	pool *pgxpool.Pool,
	recommendationID string,
) (
	model.RecDetailsModel,
	error,
) {
	var recommendation model.RecDetailsModel

	query := `
		SELECT 
            r.recommendation_id,
            r.video_id,
            r.title,
			r.creator,
            r.category,
			r.status,

            em.provider,
            em.authors,
            em.categories,
            em.thumbnail,
            em.info_url,
            em.description,
            em.published_date,
            em.page_count,

            v.video_title,
			v.video_url,
            v.thumbnail_url AS video_thumbnail_url

        FROM recommendations r

        JOIN external_metadata em
            ON r.recommendation_id = em.recommendation_id
        
        LEFT JOIN videos v
            ON r.video_id = v.video_id
        
        WHERE r.recommendation_id = $1
	`

	rows, err := pool.Query(ctx, query, recommendationID)
	if err != nil {
		return model.RecDetailsModel{}, fmt.Errorf("failed to retrive recommendation: %w", err)

	}
	defer rows.Close()

	recommendation, err = pgx.CollectExactlyOneRow(
		rows,
		pgx.RowToStructByName[model.RecDetailsModel],
	)
	if err != nil {
		return model.RecDetailsModel{}, fmt.Errorf("failed to retrive the recommendations: %w", err)
	}

	return recommendation, nil
}

func CheckRecExist(
	ctx context.Context,
	pool *pgxpool.Pool,
	recommendationID string,
) (
	bool,
	error,
) {
	var exists bool

	query := `
		SELECT 
		EXISTS(SELECT 1 FROM recommendations WHERE recommendation_id = $1)
	`

	err := pool.QueryRow(ctx, query, recommendationID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check recommendation: %w", err)
	}

	return exists, nil
}


func UpdateRecStatus (
	ctx context.Context,
	pool *pgxpool.Pool,
	recommendationID string,
	status string,
) (model.SingleRecModel, error) {
	validStatus := map[string]bool{
		"to_read": true,
		"reading": true,
		"read": true,
		"watch": true,
		"watching": true,
		"watched": true,
	}

	if !validStatus[status] {
		return model.SingleRecModel{}, fmt.Errorf(
			"invalid recommendation status: %s", 
			status,
		)
	}

	var recommendation model.SingleRecModel

	// query := `
	// 	UPDATE recommendations
	// 		SET status = $1
	// 	WHERE recommendation_id = $2
	// 	RETURNING 
	// 		recommendation_id, 
	// 		title, 
	// 		creator, 
	// 		category, 
	// 		status;
	// `

	query := `
		UPDATE recommendations
		SET status = $1
		WHERE (
			LOWER(TRIM(title)),
			category
		) = (
			SELECT 
				LOWER(TRIM(title)),
				category
			FROM recommendations
			WHERE recommendation_id = $2
		)
		RETURNING 
			recommendation_id, 
			title, 
			creator, 
			category, 
			status;
	`

	err := pool.QueryRow(
		ctx, 
		query, 
		status, 
		recommendationID,
		).Scan(
			&recommendation.RecommendationID,
			&recommendation.Title,
			&recommendation.Creator,
			&recommendation.Cateogry,
			&recommendation.Status,
		)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return recommendation, fmt.Errorf("recommendation not found")
		}

		return recommendation, fmt.Errorf(
			"failed to update recommendation status: %w",
			err,
		)
	}

	return recommendation, nil
}