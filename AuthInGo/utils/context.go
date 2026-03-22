package utils

// ContextKey is a custom type used for storing values in the context.Context object.
// Using a custom string type instead of a raw string prevents key collisions across
// different packages that might use the same string value for their keys.
type ContextKey string

const (
	// UserIDKey is used to store the authenticated user's ID in the context.
	UserIDKey ContextKey = "userID"

	// EmailKey is used to store the authenticated user's email location.
	EmailKey ContextKey = "email"

	// PayloadKey is used to pass validated JSON request bodies from middlewares to controllers.
	PayloadKey ContextKey = "payload"
)
