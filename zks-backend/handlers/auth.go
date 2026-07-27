package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"zks-backend/database" // NOTE: Ensure this matches your module name in go.mod

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// In a real production app, you would load this from an .env file!
var JwtSecret = []byte("super_secret_key_change_me_later")

// We use a custom type for context keys to prevent collisions
type ContextKey string

const UserIDKey ContextKey = "userID"

type UserCreds struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func Signup(w http.ResponseWriter, r *http.Request) {
	var creds UserCreds
	json.NewDecoder(r.Body).Decode(&creds)

	// Scramble the password mathematically
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(creds.Password), bcrypt.DefaultCost)

	// Save to the database
	_, err := database.DB.Exec("INSERT INTO users (username, password_hash) VALUES ($1, $2)", creds.Username, string(hashedPassword))
	if err != nil {
		http.Error(w, `{"error": "Username already exists"}`, http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"message": "User created successfully!"}`))
}

func Login(w http.ResponseWriter, r *http.Request) {
	var creds UserCreds
	json.NewDecoder(r.Body).Decode(&creds)

	var id int
	var hash string

	// Find the user
	err := database.DB.QueryRow("SELECT id, password_hash FROM users WHERE username=$1", creds.Username).Scan(&id, &hash)

	// Check if user exists AND password matches the hash
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(creds.Password)) != nil {
		http.Error(w, `{"error": "Invalid credentials"}`, http.StatusUnauthorized)
		return
	}

	// Generate the JWT VIP Pass (valid for 24 hours)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": id,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})
	tokenString, _ := token.SignedString(JwtSecret)

	// Send token to the frontend
	json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
}
