package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"pr-reviewer-service/services"
)

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if payload != nil {
		json.NewEncoder(w).Encode(payload)
	}
}

func respondWithError(w http.ResponseWriter, code int, errorCode, message string) {
	respondWithJSON(w, code, map[string]interface{}{
		"error": map[string]interface{}{
			"code":    errorCode,
			"message": message,
		},
	})
}

func respondWithServiceError(w http.ResponseWriter, err error) bool {
	var serviceErr *services.ServiceError
	if !errors.As(err, &serviceErr) {
		return false
	}

	status := http.StatusInternalServerError
	switch serviceErr.Code {
	case "INVALID_STATUS", "REVIEWER_NOT_ASSIGNED":
		status = http.StatusBadRequest
	case "NOT_FOUND":
		status = http.StatusNotFound
	case "CONFLICT":
		status = http.StatusConflict
	case "NO_REVIEWER_AVAILABLE":
		status = http.StatusConflict
	default:
		status = http.StatusInternalServerError
	}

	respondWithError(w, status, serviceErr.Code, serviceErr.Message)
	return true
}
