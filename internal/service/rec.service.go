package service

import (
	"context"
	"fmt"
	"reels-to-text/internal/model"
	"reels-to-text/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetAllRecService(
	ctx context.Context,
	pool *pgxpool.Pool,
) (
	model.RecAllResponseModel[[]model.AllRecModel],
	error,
) {
	var response model.RecAllResponseModel[[]model.AllRecModel]

	recommendations, err := repository.GetAllRec(
		ctx, 
		pool,
	)
	if err != nil {
		return response, err
	}

	if len(recommendations) == 0 {
		response = model.RecAllResponseModel[[]model.AllRecModel]{
			Message: "Successfully fetched all the recommendations",
			Recommendations: recommendations,
		}
		return response, fmt.Errorf("no saved videos found")
	}

	response = model.RecAllResponseModel[[]model.AllRecModel] {
		Message: "Successfully fetched all the recommendations",
		Recommendations: recommendations,
	}

	return response, nil
}

func GetRecByQueryService(
	ctx context.Context,
	pool *pgxpool.Pool,
	queryField string,
	data string,
) (
	model.RecAllResponseModel[[]model.AllRecModel],
	error,
) {
	var response model.RecAllResponseModel[[]model.AllRecModel]

	recommendations, err := repository.GetRecByQuery(
		ctx, 
		pool,
		queryField,
		data,
	)
	if err != nil {
		return response, err
	}

	if len(recommendations) == 0 {
		response = model.RecAllResponseModel[[]model.AllRecModel]{
			Message: "Successfully fetched all the recommendations",
			Recommendations: recommendations,
		}
		return response, nil
	}

	response = model.RecAllResponseModel[[]model.AllRecModel] {
		Message: "Successfully fetched all the recommendations",
		Recommendations: recommendations,
	}

	return response, nil
}


func GetRecDetailsService(
	ctx context.Context,
	pool *pgxpool.Pool,
	recommendationID string,
) (
	model.RecDetailsResponseModel[model.RecDetailsModel],
	error,
) {
	var response model.RecDetailsResponseModel[model.RecDetailsModel]

	doesExists, err := repository.CheckRecExist(
		ctx,
		pool,
		recommendationID,
	)
	if err != nil {
		return model.RecDetailsResponseModel[model.RecDetailsModel]{}, err
	}

	if !doesExists {
		return model.RecDetailsResponseModel[model.RecDetailsModel]{}, 
				fmt.Errorf("Invalid recommendationID")
	}

	recommendations, err := repository.GetRecDetails(
		ctx, 
		pool,
		recommendationID,
	)
	if err != nil {
		return model.RecDetailsResponseModel[model.RecDetailsModel]{}, err
	}

	response = model.RecDetailsResponseModel[model.RecDetailsModel] {
		Message: "Successfully fetched all the recommendations",
		Recommendation: recommendations,
	}

	return response, nil
}