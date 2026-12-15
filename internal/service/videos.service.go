package service

import (
	"context"
	"fmt"
	"reels-to-text/internal/model"
	"reels-to-text/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RetriveAllVideoService(
	ctx context.Context,
	pool *pgxpool.Pool,
) (
	model.AllVideoResponse[[]model.AllVidoesModel],
	error,
) {
	var response model.AllVideoResponse[[]model.AllVidoesModel]

	videos, err := repository.GetVideo(ctx, pool)
	if err != nil {
		return response, err
	}

	if len(videos) == 0 {
		response = model.AllVideoResponse[[]model.AllVidoesModel]{
			Message: "Successfully fetched all the videos",
			Videos:  videos,
		}
		return response, fmt.Errorf("no saved videos found")
	}

	response = model.AllVideoResponse[[]model.AllVidoesModel]{
		Message: "Successfully fetched the videos",
		Videos:  videos,
	}

	return response, nil
}

func RetriveVideoQueryService(
	ctx context.Context,
	pool *pgxpool.Pool,
	queryString string,
	data string,
) (
	model.AllVideoResponse[[]model.AllVidoesModel],
	error,
) {
	var response model.AllVideoResponse[[]model.AllVidoesModel]

	videos, err := repository.GetVideoByFilter(
		ctx,
		pool,
		queryString,
		data,
	)
	if err != nil {
		return response, err
	}

	if len(videos) == 0 {
		response = model.AllVideoResponse[[]model.AllVidoesModel]{
			Message: "Successfully fetched the videos",
			Videos:  videos,
		}
		return response, nil
	}

	response = model.AllVideoResponse[[]model.AllVidoesModel]{
		Message: "Successfully fetched the videos",
		Videos:  videos,
	}

	return response, nil
}

func VideoDetailService(
	ctx context.Context,
	pool *pgxpool.Pool,
	videoID string,
) (
	model.VideoDetailResponse[model.VideoDetailsModel],
	error,
) {
	var response model.VideoDetailResponse[model.VideoDetailsModel]

	video, err := repository.GetVideoDetails(
		ctx,
		pool,
		videoID,
	)
	if err != nil {
		return response, err
	}

	response = model.VideoDetailResponse[model.VideoDetailsModel] {
		Message: "Successfully retrived the video details",
		Video: video,
	}

	return response, nil
}

func DeleteVideoService (
	ctx context.Context,
	pool *pgxpool.Pool,
	videoID string,
) (
	model.VideoDeleteResponse,
	error,
) {
	err := repository.DeleteVideo(
		ctx, 
		pool,
		videoID,
	)
	if err != nil {
		return model.VideoDeleteResponse{}, err
	}

	response := model.VideoDeleteResponse{
		Message: fmt.Sprintf("Successfully deleted the video: %s", videoID),
		VideoID: videoID,
	}

	return response, nil
}