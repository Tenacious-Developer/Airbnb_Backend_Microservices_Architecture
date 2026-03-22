package utils

import (
	"encoding/json"
	"net/http"
)

// SuccessResponse defines the standard payload wrapper for a successful API request.
// It standardizes JSON responses across the application making front-end consumption easier.
type SuccessResponse struct {
	Success bool        `json:"success"` // Always true for successful requests
	Message string      `json:"message"` // Human-readable success message
	Data    interface{} `json:"data"`    // The actual payload data (any struct/slice)
}

// ErrorResponse defines the standard payload wrapper for a failed API request.
type ErrorResponse struct {
	Success bool   `json:"success"` // Always false for failed requests
	Message string `json:"message"` // Human-readable error implication
	Error   string `json:"error"`   // Raw error message (useful for client-side debugging)
}

// WriteJsonSuccessResponse is a utility wrapper to format and send successful JSON data.
func WriteJsonSuccessResponse(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json") // Set header so client parses response natively 
	w.WriteHeader(statusCode) // Send HTTP status code (e.g. 200 OK)

	response := SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	}

	// Marshals the response struct into JSON bytes directly into the ResponseWriter stream
	json.NewEncoder(w).Encode(response)
}

// WriteJsonErrorResponse is a utility wrapper to format and send failed JSON data.
func WriteJsonErrorResponse(w http.ResponseWriter, statusCode int, message string, err error) {
	w.Header().Set("Content-Type", "application/json") 
	w.WriteHeader(statusCode) // Send HTTP status code (e.g. 400 Bad Request, 500 Server Error)

	errorMessage := ""
	if err != nil {
		errorMessage = err.Error()
	}

	response := ErrorResponse{
		Success: false,
		Message: message,
		Error:   errorMessage,
	}

	json.NewEncoder(w).Encode(response)
}