package main

import (
	"fmt"
	"net/http"

	"github.com/rs/cors"

	"zks-backend/database"
	"zks-backend/handlers"
	"zks-backend/middleware"
)

func main() {
	database.Connect()

	mux := http.NewServeMux()

	// -----------------------------------------
	// PUBLIC ROUTES (No JWT Required)
	// -----------------------------------------
	mux.HandleFunc("/api/signup", handlers.Signup)
	mux.HandleFunc("/api/login", handlers.Login)

	// -----------------------------------------
	// PROTECTED ROUTES (JWT Required)
	// -----------------------------------------

	// Wrap the secrets logic in an http.HandlerFunc, then pass it to the Auth middleware
	secretsHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handlers.SaveSecret(w, r)
		} else if r.Method == http.MethodGet {
			handlers.GetSecret(w, r)
		}
	})
	mux.Handle("/api/secrets", middleware.RequireAuth(secretsHandler))

	// Wrap the keys logic and pass it to the Auth middleware
	keysHandler := http.HandlerFunc(handlers.GetAllKeys)
	mux.Handle("/api/keys", middleware.RequireAuth(keysHandler))

	// -----------------------------------------
	// MIDDLEWARE WRAPPERS (CORS & Rate Limiter)
	// -----------------------------------------

	// 1. Configure CORS rules
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost"}, // Whitelist your React app
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
	})

	// 2. Chain the middlewares:
	// First protect against DDoS with RateLimit, then handle cross-origin requests with CORS.
	handler := c.Handler(middleware.RateLimit(mux))

	fmt.Println("🛡️ Secure Multi-Tenant Backend is ready! Listening on http://localhost:8080 ...")

	// 3. Start the server
	err := http.ListenAndServe(":8080", handler)
	if err != nil {
		fmt.Println("Server failed to start:", err)
	}
}
