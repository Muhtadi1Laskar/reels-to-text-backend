package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"reels-to-text/internal/config/database"
	"reels-to-text/internal/handler"
	"reels-to-text/internal/middleware"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Error loading .env files")
	}

	db, err := database.ConnectDB()
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	fmt.Println("Connected to PostgreSQL")

	mux := http.NewServeMux()
	PORT := os.Getenv("PORT")

	mux.HandleFunc(
		"/api/v1/healthCheck",
		handler.HealthCheck,
	)

	mux.HandleFunc(
		"/api/v1/videos/all",
		func(w http.ResponseWriter, r *http.Request) {
			handler.RetriveAllVideoHandler(w, r, r.Context(), db)
		})

	mux.HandleFunc(
		"/api/v1/videos/all/filter",
		func(w http.ResponseWriter, r *http.Request) {
			handler.RetriveVideoQueryHandler(w, r, r.Context(), db)
		})

	mux.HandleFunc(
		"/api/v1/videos/{videoID}",
		func(w http.ResponseWriter, r *http.Request) {
			handler.VideoDetailsHandler(w, r, r.Context(), db)
		})

	mux.HandleFunc(
		"/api/v1/videos/delete/{videoID}",
		func(w http.ResponseWriter, r *http.Request) {
			handler.DeleteVideoHandler(w, r, r.Context(), db)
		})

	mux.HandleFunc(
		"/api/v1/recommendations/all",
		func(w http.ResponseWriter, r *http.Request) {
			handler.RetriveAllRecHandler(w, r, r.Context(), db)
		})

	mux.HandleFunc(
		"/api/v1/recommendations/all/filter",
		func(w http.ResponseWriter, r *http.Request) {
			handler.RetriveRecQueryHandler(w, r, r.Context(), db)
		})

	mux.HandleFunc(
		"/api/v1/recommendations/{recommendationID}",
		func(w http.ResponseWriter, r *http.Request) {
			handler.RetriveRecDetailsHandler(w, r, r.Context(), db)
		})

	mux.HandleFunc(
		"/api/v1/recommendations/{recommendationID}/update",
		func(w http.ResponseWriter, r *http.Request) {
			handler.UpdateRecStatusHandler(w, r, r.Context(), db)
		})

	mux.HandleFunc(
		"/api/v1/job/create",
		func(w http.ResponseWriter, r *http.Request) {
			handler.StartJobHandler(w, r, r.Context(), db)
		})

	mux.HandleFunc(
		"/api/v1/job/update/{jobID}",
		func(w http.ResponseWriter, r *http.Request) {
			handler.GetJobStatusUpdate(w, r, r.Context(), db)
		})

	fmt.Println("Server is running on 8080")

	http.ListenAndServe(":"+PORT, middleware.EnableCORS(mux))
}
