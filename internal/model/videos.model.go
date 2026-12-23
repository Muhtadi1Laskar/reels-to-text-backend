package model

import "time"

type AllVidoesModel struct {
	VideoID       string  `json:"video_id" db:"video_id"`
	VideoTitle    string  `json:"video_title" db:"video_title"`
	AccountID     string  `json:"account_id" db:"account_id"`
	VideoURL      *string `json:"video_url" db:"video_url"`
	ThumbnailURL  *string `json:"thumbnail_url" db:"thumbnail_url"`
	VideoCategory *string `json:"video_category" db:"video_category"`
}

type Recommendations struct {
	RecommendationID        *string `json:"recommendation_id" db:"recommendation_id"`
	Title                   *string `json:"title" db:"title"`
	RecomendedCreator       *string `json:"recommendation_creator" db:"recommendation_creator"`
	Category                *string `json:"category" db:"category"`
	ThumbnailURL            *string `json:"thumbnail" db:"thumbnail"`
	PageCount               *int    `json:"page_count" db:"page_count"`
	ExternalMetadataCreator []string `json:"external_metadata_creator" db:"external_metadata_creator"`
}

type VideoDetailsModel struct {
	VideoID           string  `json:"video_id" db:"video_id"`
	VideoTitle        string  `json:"video_title" db:"video_title"`
	AccountID         string  `json:"account_id" db:"account_id"`
	VideoURL          *string `json:"video_url" db:"video_url"`
	VideoThumbnailURL *string `json:"video_thumbnail_url" db:"video_thumbnail_url"`
	VideoCategory     *string `json:"video_category" db:"video_category"`
	VideoCreatedAt    *string `json:"video_created_at" db:"video_created_at"`
	EmbeddedURL       *string `json:"embedded_url" db:"embedded_url"`
	KeyTakeaway       *string `json:"key_takeaway" db:"key_takeaway"`

	Recommendations []Recommendations `json:"recommendations" db:"recommendations"`
}

type RawVideoDetailsModel struct {
	VideoID                 string    `json:"video_id" db:"video_id"`
	VideoTitle              string    `json:"video_title" db:"video_title"`
	AccountID               string    `json:"account_id" db:"account_id"`
	VideoURL                *string   `json:"video_url" db:"video_url"`
	VideoThumbnailURL       *string   `json:"video_thumbnail_url" db:"video_thumbnail_url"`
	VideoCategory           *string   `json:"video_category" db:"video_category"`
	VideoCreatedAt          time.Time `json:"video_created_at" db:"video_created_at"`
	EmbeddedURL             *string   `json:"embedded_url" db:"embedded_url"`
	KeyTakeaway             *string   `json:"key_takeaway" db:"key_takeaway"`
	RecommendationID        *string   `json:"recommendation_id" db:"recommendation_id"`
	Title                   *string   `json:"title" db:"title"`
	RecomendedCreator       *string   `json:"recommendation_creator" db:"recommendation_creator"`
	Category                *string   `json:"category" db:"category"`
	ThumbnailURL            *string   `json:"thumbnail" db:"thumbnail"`
	PageCount               *int      `json:"page_count" db:"page_count"`
	ExternalMetadataCreator []string   `json:"external_metadata_creator" db:"external_metadata_creator"`
}

type AllVideoResponse[T any] struct {
	Message string `json:"message"`
	Videos  T      `json:"videos"`
}

type VideoDetailResponse[T any] struct {
	Message string `json:"message"`
	Video   T      `json:"video"`
}

type VideoDeleteResponse struct {
	Message string `json:"message"`
	VideoID string `json:"videoID"`
}
