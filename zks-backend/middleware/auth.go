package middleware

import (
	"context"
	"net/http"
	"strings"

	"zks-backend/handlers" // Update this if your module name is different

	"github.com/golang-jwt/jwt/v5"
)

// We use a custom type for context keys to prevent collisions
//type contextKey string

//const UserIDKey contextKey = "userID"

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Grab the token from the "Authorization: Bearer <token>" header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			http.Error(w, `{"error": "Unauthorized: Missing or invalid token"}`, http.StatusUnauthorized)
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// 2. Validate the token using the exact same secret used to create it
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return handlers.JwtSecret, nil
		})

		if err != nil || !token.Valid {
			http.Error(w, `{"error": "Unauthorized: Token expired or invalid"}`, http.StatusUnauthorized)
			return
		}

		// 3. Extract the claims (the data inside the JWT)
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, `{"error": "Unauthorized: Invalid token claims"}`, http.StatusUnauthorized)
			return
		}

		// JSON numbers are parsed as float64 by default, so we cast it to an int
		userID := int(claims["user_id"].(float64))

		// 4. Attach the user_id to the request context and pass it to the next handler
		//ctx := context.WithValue(r.Context(), UserIDKey, userID)
		//next.ServeHTTP(w, r.WithContext(ctx))

		// Use the ContextKey exported from the handlers package!
		ctx := context.WithValue(r.Context(), handlers.UserIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
