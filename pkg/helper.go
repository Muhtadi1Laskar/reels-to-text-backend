package pkg

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"

	"github.com/go-playground/validator/v10"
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

func ReadRequestBody (r *http.Request, target interface{}) error {
	reqBody, err := io.ReadAll(r.Body)
	if err != nil {
		return  fmt.Errorf("unable to read request body: %w", err)
	}
	defer r.Body.Close()

	if err := json.Unmarshal(reqBody, target); err != nil {
		return fmt.Errorf("failed to read request body: %w", err)
	}

	validate := validator.New()
	err = validate.Struct(target)
	if err != nil {
		return fmt.Errorf("request body validation failed: %w", err)
	}

	return nil
}

func IsValidUUIDRegex (u string) bool {
	var uuidRegex = regexp.MustCompile(
		`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89abAB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`,
	)
	return  uuidRegex.MatchString(u)
}