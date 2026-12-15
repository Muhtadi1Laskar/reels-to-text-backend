package handler

import (
	"context"
	"net/http"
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
	searchTerm := queryParam.Get("category")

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
		"category",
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