package model

// import "time"

type AllRecModel struct {
	RecommendationID string  `json:"recommendation_id" db:"recommendation_id"`
	VideoID          string  `json:"video_id" db:"video_id"`
	Title            *string `json:"title" db:"title"`
	Creator          *string `json:"creator" db:"creator"`
	Cateogry         *string `json:"category" db:"category"`
	Thumbnail        *string `json:"thumbnail" db:"thumbnail"`
	PageCount        *int    `json:"page_count" db:"page_count"`
	Status           *string `json:"status" db:"status"`
	ExternalMetadataCreator []string `json:"external_metadata_creator" db:"external_metadata_creator"`
}

type SingleRecModel struct {
	RecommendationID string  `json:"recommendation_id" db:"recommendation_id"`
	Title            *string `json:"title" db:"title"`
	Creator          *string `json:"creator" db:"creator"`
	Cateogry         *string `json:"category" db:"category"`
	Status           *string `json:"status" db:"status"`
}

type RecDetailsModel struct {
	RecommendationID string  `json:"recommendation_id" db:"recommendation_id"`
	VideoID          string  `json:"video_id" db:"video_id"`
	Title            *string `json:"title" db:"title"`
	Creator          *string `json:"creator" db:"creator"`
	Cateogry         *string `json:"category" db:"category"`

	Provider      *string  `json:"provider" db:"provider"`
	Authors       []string `json:"authors" db:"authors"`
	Categories    []string `json:"categories" db:"categories"`
	Thumbnail     *string  `json:"thumbnail" db:"thumbnail"`
	InfoURL       *string  `json:"info_url" db:"info_url"`
	Description   *string  `json:"description" db:"description"`
	PublishedDate *string  `json:"published_date" db:"published_date"`
	PageCount     *int     `json:"page_count" db:"page_count"`
	Status        *string  `json:"status" db:"status"`

	VideoTitle        *string `json:"video_title" db:"video_title"`
	VideoThumbnailURL *string `json:"video_thumbnail_url" db:"video_thumbnail_url"`
	VideoURL          *string `json:"video_url" db:"video_url"`
}

type RecAllResponseModel[T any] struct {
	Message         string `json:"message" db:"message"`
	Recommendations T      `json:"recommendations"`
}

type RecDetailsResponseModel[T any] struct {
	Message        string `json:"message" db:"message"`
	Recommendation T      `json:"recommendation"`
}

type RecUpdateResponseModel[T any] struct {
	Message        string `json:"message"`
	Recommendation T      `json:"recommendation"`
}

type UpdateRequestModel struct {
	Status string `json:"status" validate:"required"`
}
