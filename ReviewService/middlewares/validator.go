package middlewares

import (
	"ReviewService/dto"
	"ReviewService/utils"
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-playground/validator/v10"
)

// Global validator instance strictly to cache struct info
// go-playground validator caches struct structs and should be a singleton
var validate = validator.New()

// ReviewCreateRequestValidator is a middleware that intercepts HTTP requests
// for POST /reviews. It reads the JSON body, validates it, and injects 
// the parsed struct directly into the request context for the controller to use.
func ReviewCreateRequestValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload dto.CreateReviewRequestDTO

		// Decode the incoming incoming stream into our struct
		// Fails if the JSON is malformed
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Invalid JSON payload", err)
			return
		}

		// Validate the struct against `validate:"..."` tags defined in the DTO
		// Fails if any required fields are missing or constraints (min/max) are violated
		if err := validate.Struct(payload); err != nil {
			utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Validation failed", err)
			return
		}

		// Attach the validated parsed struct to the Request Context
		// to avoid parsing it again inside the controller
		ctx := context.WithValue(r.Context(), "payload", payload)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ReviewUpdateRequestValidator is similarly a middleware for intercepting
// HTTP requests to PUT /reviews/{id}. Works exactly like ReviewCreateRequestValidator
// but targets a different DTO.
func ReviewUpdateRequestValidator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload dto.UpdateReviewRequestDTO

		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Invalid JSON payload", err)
			return
		}

		if err := validate.Struct(payload); err != nil {
			utils.WriteJsonErrorResponse(w, http.StatusBadRequest, "Validation failed", err)
			return
		}

		ctx := context.WithValue(r.Context(), "payload", payload)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}