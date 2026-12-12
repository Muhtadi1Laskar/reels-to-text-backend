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