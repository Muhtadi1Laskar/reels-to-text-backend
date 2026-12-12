package handler

import (
	"context"
	"net/http"
	"reels-to-text/internal/service"
	"reels-to-text/pkg"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RetriveAllVideoHandler(
	w http.ResponseWriter,
	r *http.Request,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	response, err := service.RetriveAllVideoService(ctx, pool)
	if err != nil {
		pkg.WriteError(
			w,
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	pkg.WriteJSONResponse(w, http.StatusOK, response)
}

func RetriveVideoQueryHandler(
	w http.ResponseWriter,
	r *http.Request,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	queryParams := r.URL.Query()
	searchTerm := queryParams.Get("category")

	response, err := service.RetriveVideoQueryService(
		ctx,
		pool,
		"video_category",
		searchTerm,
	)
	if err != nil {
		pkg.WriteError(
			w,
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	pkg.WriteJSONResponse(w, http.StatusOK, response)
}

func VideoDetailsHandler(
	w http.ResponseWriter,
	r *http.Request,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	videoID := r.PathValue("videoID")

	response, err := service.VideoDetailService(
		ctx,
		pool,
		videoID,
	)
	if err != nil {
		pkg.WriteError(
			w, 
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	pkg.WriteJSONResponse(w, http.StatusOK, response)
}