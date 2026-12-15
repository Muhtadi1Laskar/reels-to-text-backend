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

	if searchTerm == "" {
		pkg.WriteError(
			w,
			http.StatusBadRequest,
			"Please provide the category as query",
		)
		return
	}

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

	if videoID == "" {
		pkg.WriteError(
			w,
			http.StatusBadRequest,
			"Please provide a videoID",
		)
		return
	}

	if !pkg.IsValidUUIDRegex(videoID) {
		pkg.WriteError(
			w,
			http.StatusBadRequest,
			"Please provide a valid videoID",
		)
		return
	}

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

func DeleteVideoHandler(
	w http.ResponseWriter,
	r *http.Request,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	videoID := r.PathValue("videoID")

	if videoID == "" {
		pkg.WriteError(
			w,
			http.StatusBadRequest,
			"Please provide a videoID",
		)
		return
	}

	if !pkg.IsValidUUIDRegex(videoID) {
		pkg.WriteError(
			w,
			http.StatusBadRequest,
			"Please provide a valid videoID",
		)
		return
	}

	response, err := service.DeleteVideoService(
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


func HealthCheck (
	w http.ResponseWriter,
	r *http.Request,
) {
	type HealthCheckModel struct {
		Message string `json:"message"`
	}

	response := HealthCheckModel{
		Message: "Hello World",
	}

	pkg.WriteJSONResponse(w, http.StatusOK, response)
}