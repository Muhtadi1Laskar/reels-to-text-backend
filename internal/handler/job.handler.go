package handler

import (
	"context"
	"net/http"
	"reels-to-text/internal/model"
	"reels-to-text/internal/service"
	"reels-to-text/pkg"

	"github.com/jackc/pgx/v5/pgxpool"
)

func StartJobHandler(
	w http.ResponseWriter,
	r *http.Request,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	var requestBody model.JobRequestModel

	if err := pkg.ReadRequestBody(r, &requestBody); err != nil {
		pkg.WriteError(
			w,
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	videoURL := requestBody.URL

	responseBody, err := service.CreateJobService(
		ctx,
		pool,
		videoURL,
	)
	if err != nil {
		pkg.WriteError(
			w,
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	pkg.WriteJSONResponse(w, http.StatusOK, responseBody)
}


func GetJobStatusUpdate(
	w http.ResponseWriter,
	r *http.Request,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	jobID := r.PathValue("jobID")

	if jobID == "" {
		pkg.WriteError(
			w,
			http.StatusBadRequest,
			"Please provide a valid joID",
		)
		return
	}

	if !pkg.IsValidUUIDRegex(jobID) {
		pkg.WriteError(
			w,
			http.StatusBadRequest,
			"Please provide a valid joID",
		)
		return
	}

	responseBody, err := service.CheckJobStatusService(
		ctx,
		pool,
		jobID,
	)
	if err != nil {
		pkg.WriteError(
			w,
			http.StatusInternalServerError,
			err.Error(),
		)
		return
	}

	pkg.WriteJSONResponse(w, http.StatusOK, responseBody)
}