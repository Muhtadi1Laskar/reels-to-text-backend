package repository

import (
	"context"
	"fmt"
	"reels-to-text/internal/model"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetVideo(
	ctx context.Context,
	pool *pgxpool.Pool,
) (
	[]model.AllVidoesModel,
	error,
) {
	var videos []model.AllVidoesModel

	query := `
		SELECT 
            video_id, 
            video_title, 
            account_id,
            video_url,
            thumbnail_url,
            video_category
        FROM videos
		ORDER BY created_at DESC;
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to retrive videos: %w", err)
	}
	defer rows.Close()

	videos, err = pgx.CollectRows(
		rows,
		pgx.RowToStructByName[model.AllVidoesModel],
	)
	if err != nil {
		return nil, fmt.Errorf("failed to retrive all videos")
	}

	return videos, nil
}

func GetVideoByFilter[T any](
	ctx context.Context,
	pool *pgxpool.Pool,
	queryField string,
	data T,
) (
	[]model.AllVidoesModel,
	error,
) {
	var videos []model.AllVidoesModel

	query := fmt.Sprintf(`
		SELECT
			video_id,
			account_id,
			video_title,
			video_url,
			thumbnail_url,
			video_category
		FROM videos
			WHERE %s = $1;
	`, queryField)

	rows, err := pool.Query(ctx, query, data)
	if err != nil {
		return nil, fmt.Errorf("failed to retrive video: %w", err)
	}
	defer rows.Close()

	videos, err = pgx.CollectRows(
		rows,
		pgx.RowToStructByName[model.AllVidoesModel],
	)
	if err != nil {
		return nil, fmt.Errorf("failed to retrive all videos")
	}

	return videos, nil
}

func GetVideoDetails(
	ctx context.Context,
	pool *pgxpool.Pool,
	videoID string,
) (model.VideoDetailsModel, error) {
	query := `
		SELECT
			v.video_id,
			v.video_title,
			v.account_id,
			v.video_url,
			v.thumbnail_url AS video_thumbnail_url,
			v.video_category,
			v.created_at AS video_created_at,
			v.embedded_url,
			v.key_takeaway,

			r.recommendation_id,
			r.title,
			r.creator AS recommendation_creator,
			r.category,

			em.thumbnail,
			em.page_count,
			em.authors AS external_metadata_creator
		
		FROM videos v

		JOIN recommendations r
			ON v.video_id = r.video_id
		
		LEFT JOIN external_metadata em
			ON r.recommendation_id = em.recommendation_id
		
		WHERE v.video_id = $1
		ORDER BY v.created_at DESC;
	`

	row, err := pool.Query(ctx, query, videoID)
	if err != nil {
		return model.VideoDetailsModel{}, fmt.Errorf("failed to retrive video: %w", err)
	}
	defer row.Close()

	videoDetail, err := pgx.CollectRows(
		row,
		pgx.RowToStructByName[model.RawVideoDetailsModel],
	)

	if err != nil {
		return model.VideoDetailsModel{}, fmt.Errorf("failed to retrive the video %w", err)
	}

	var video model.VideoDetailsModel
	var recommendations []model.Recommendations

	for i := 0; i < len(videoDetail); i++ {
		recommendations = append(recommendations, model.Recommendations{
			RecommendationID:  videoDetail[i].RecommendationID,
			Title:             videoDetail[i].Title,
			RecomendedCreator: videoDetail[i].RecomendedCreator,
			Category:          videoDetail[i].Category,
			// Status: videoDetail[i].Status,
			ThumbnailURL: videoDetail[i].ThumbnailURL,
			PageCount:    videoDetail[i].PageCount,
			ExternalMetadataCreator: videoDetail[i].ExternalMetadataCreator,
		})
	}

	videoCreatedAt := videoDetail[0].VideoCreatedAt.Format(time.RFC3339)
	video = model.VideoDetailsModel{
		VideoID:           videoDetail[0].VideoID,
		AccountID:         videoDetail[0].AccountID,
		VideoTitle:        videoDetail[0].VideoTitle,
		VideoURL:          videoDetail[0].VideoURL,
		VideoThumbnailURL: videoDetail[0].VideoThumbnailURL,
		VideoCategory:     videoDetail[0].VideoCategory,
		VideoCreatedAt:    &videoCreatedAt,
		EmbeddedURL:       videoDetail[0].EmbeddedURL,
		KeyTakeaway:       videoDetail[0].KeyTakeaway,

		Recommendations: recommendations,
	}

	return video, nil
}

func DeleteVideo(
	ctx context.Context,
	pool *pgxpool.Pool,
	videoID string,
) error {
	query := `
		DELETE FROM videos
		WHERE video_id = $1;
	`
	result, err := pool.Exec(
		ctx,
		query,
		videoID,
	)
	if err != nil {
		return fmt.Errorf("failed to deleted the video: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("job not found: %w", err)
	}

	return nil
}
