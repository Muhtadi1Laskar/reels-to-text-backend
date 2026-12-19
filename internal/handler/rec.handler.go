package handler

import (
	"context"
	"net/http"
	"reels-to-text/internal/model"
	"reels-to-text/internal/service"
	"reels-to-text/pkg"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RetriveAllRecHandler(
	w http.ResponseWriter,
	r *http.Request,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	response, err := service.GetAllRecService(
		ctx,
		pool,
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


func RetriveRecQueryHandler(
	w http.ResponseWriter,
	r *http.Request,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	queryParam := r.URL.Query()
	var searchTerm string
	var queryField string

	if category := queryParam.Get("category"); category != "" {
		searchTerm = category
		queryField = "category"
	}

	if status := queryParam.Get("status"); status != "" {
		searchTerm = status
		queryField = "status"
	}

	if searchTerm == "" {
		pkg.WriteError(
			w, 
			http.StatusBadRequest,
			"Please provide the category as query",
		)
		return
	}

	response, err := service.GetRecByQueryService(
		ctx,
		pool,
		queryField,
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


func RetriveRecDetailsHandler(
	w http.ResponseWriter,
	r *http.Request,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	recommendationID := r.PathValue("recommendationID")

	if recommendationID == "" {
		pkg.WriteError(
			w, 
			http.StatusBadRequest,
			"Please provide a valid recommendationID in the url",
		)
	}

	if !pkg.IsValidUUIDRegex(recommendationID) {
		pkg.WriteError(
			w, 
			http.StatusBadRequest,
			"Please provide a valid recommendationID in the URL",
		)
		return
	}

	response, err := service.GetRecDetailsService(
		ctx,
		pool,
		recommendationID,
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


func UpdateRecStatusHandler(
	w http.ResponseWriter,
	r *http.Request,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	var requestBody model.UpdateRequestModel

	recommendationID := r.PathValue("recommendationID")

	if recommendationID == "" {
		pkg.WriteError(
			w, 
			http.StatusBadRequest,
			"Please provide a valid recommendationID in the url",
		)
	}

	if !pkg.IsValidUUIDRegex(recommendationID) {
		pkg.WriteError(
			w, 
			http.StatusBadRequest,
			"Please provide a valid recommendationID in the URL",
		)
		return
	}

	if err := pkg.ReadRequestBody(r, &requestBody); err != nil {
		pkg.WriteError(
			w, 
			http.StatusInternalServerError,
			err.Error(),
		)
		return 
	}

	status := requestBody.Status

	responseBody, err := service.UpdateRecStatusService(
		ctx,
		pool,
		recommendationID,
		status,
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