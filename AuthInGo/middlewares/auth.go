package middlewares

import (
	env "AuthInGo/config/env"
	repo "AuthInGo/db/repositories"
	"AuthInGo/utils"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// JWTAuthMiddleware intercepts incoming HTTP requests, validates the JWT in the Authorization header,
// and extracts the user's ID and email into the request context for downstream handlers.
func JWTAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		// 1. Ensure the Authorization header exists
		if authHeader == "" {
			http.Error(w, "Authorization header is required", http.StatusUnauthorized)
			return
		}

		// 2. Validate the Bearer prefix
		if !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, "Authorization header must start with Bearer", http.StatusUnauthorized)
			return
		}

		// 3. Extract the actual token string
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			http.Error(w, "Token is required", http.StatusUnauthorized)
			return
		}

		claims := jwt.MapClaims{}

		// 4. Parse and validate the token using the secret key
		_, err := jwt.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(env.GetString("JWT_SECRET", "TOKEN")), nil
		})

		if err != nil {
			http.Error(w, "Invalid token: "+err.Error(), http.StatusUnauthorized)
			return
		}

		// 5. Extract claims ensuring correct types (JWT numbers are unmarshaled as float64)
		userId, okId := claims["id"].(float64)
		email, okEmail := claims["email"].(string)

		if !okId || !okEmail {
			http.Error(w, "Invalid token claims", http.StatusUnauthorized)
			return
		}

		fmt.Println("Authenticated user ID:", int64(userId), "Email:", email)

		// 6. Store the extracted details into the request context using type-safe keys
		ctx := context.WithValue(r.Context(), utils.UserIDKey, strconv.FormatFloat(userId, 'f', 0, 64))
		ctx = context.WithValue(ctx, utils.EmailKey, email)

		// 7. Pass the request with the updated context to the next handler
		next.ServeHTTP(w, r.WithContext(ctx))

	})
}

// RequireAllRoles creates a middleware that checks if the authenticated user has ALL of the specified roles.
// It relies on the UserRoleRepository which is injected at initialization to avoid re-opening DB connections.
func RequireAllRoles(urr repo.UserRoleRepository, roles ...string) func(http.Handler) http.Handler {

	// Return the actual middleware constructor function
	return func(next http.Handler) http.Handler {

		// Return the HTTP handler to process the request
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// 1. Extract the userID from context (set by JWTAuthMiddleware)
			userIdStr, ok := r.Context().Value(utils.UserIDKey).(string)
			if !ok {
				http.Error(w, "User ID missing from context", http.StatusUnauthorized)
				return
			}
			
			userId, err := strconv.ParseInt(userIdStr, 10, 64)
			if err != nil {
				http.Error(w, "Invalid user ID", http.StatusUnauthorized)
				return
			}

			// 2. Query the database using the injected repository
			hasAllRoles, hasAllRolesErr := urr.HasAllRoles(userId, roles)
			fmt.Println("userid", userId, "roles", roles, "hasAllRoles", hasAllRoles)
			if hasAllRolesErr != nil {
				http.Error(w, "Error checking user roles: "+hasAllRolesErr.Error(), http.StatusInternalServerError)
				return
			}

			// 3. Deny access if missing any of the required roles
			if !hasAllRoles {
				http.Error(w, "Forbidden: You do not have the required roles", http.StatusForbidden)
				return
			}

			fmt.Println("User has all required roles:", roles)

			// 4. User is authorized, proceed to the next handler
			next.ServeHTTP(w, r)
		})
	}
}

// RequireAnyRole creates a middleware that checks if the authenticated user has ANY of the specified roles.
func RequireAnyRole(urr repo.UserRoleRepository, roles ...string) func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			userIdStr, ok := r.Context().Value(utils.UserIDKey).(string)
			if !ok {
				http.Error(w, "User ID missing from context", http.StatusUnauthorized)
				return
			}
			userId, err := strconv.ParseInt(userIdStr, 10, 64)
			if err != nil {
				http.Error(w, "Invalid user ID", http.StatusUnauthorized)
				return
			}

			// Query the database using the injected repository to verify role inclusion
			hasAnyRole, hasAnyRolesErr := urr.HasAnyRole(userId, roles)
			fmt.Println("userid", userId, "roles", roles, "hasAnyRole", hasAnyRole)
			if hasAnyRolesErr != nil {
				http.Error(w, "Error checking user roles: "+hasAnyRolesErr.Error(), http.StatusInternalServerError)
				return
			}

			// Deny access if they don't possess at least one suitable role
			if !hasAnyRole {
				http.Error(w, "Forbidden: You do not have the required roles", http.StatusForbidden)
				return
			}

			fmt.Println("User has at least one required role:", roles)

			// Authorized, continue
			next.ServeHTTP(w, r)
		})
	}
}