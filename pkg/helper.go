package pkg

import (
	"encoding/json"
	"net/http"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func WriteJSONResponse(
	w http.ResponseWriter,
	statusCode int,
	response interface{},
) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}


func WriteError(
	w http.ResponseWriter,
	statusCode int,
	err string,
) {
	WriteJSONResponse(
		w, 
		statusCode, 
		ErrorResponse{ Error: err },
	)
}