package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"zks-backend/database"
)

type SecretRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func SaveSecret(w http.ResponseWriter, r *http.Request) {
	// 1. Extract the user ID from the JWT context
	userID := r.Context().Value(UserIDKey).(int)

	var req SecretRequest
	json.NewDecoder(r.Body).Decode(&req)

	// 2. Save the secret, binding it specifically to this user's ID
	// Note: We use a compound ON CONFLICT (user_id, key) so multiple users can use the same key name!
	_, err := database.DB.Exec(`
		INSERT INTO secrets (user_id, key, value) 
		VALUES ($1, $2, $3) 
		ON CONFLICT (user_id, key) DO UPDATE SET value = EXCLUDED.value
	`, userID, req.Key, req.Value)

	if err != nil {
		// Add this line to print the actual PostgreSQL error to your Docker logs
		fmt.Println("DB Error during save:", err)
		http.Error(w, `{"error": "Failed to save secret"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message": "Secret saved securely!"}`))
}

func GetSecret(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int)
	key := r.URL.Query().Get("key")

	var value string
	// Notice the added WHERE user_id=$1. This is the magic of data isolation.
	err := database.DB.QueryRow("SELECT value FROM secrets WHERE user_id=$1 AND key=$2", userID, key).Scan(&value)
	if err != nil {
		http.Error(w, `{"error": "Secret not found or you do not have permission"}`, http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"value": value})
}

func GetAllKeys(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int)

	// Only fetch keys that belong to this specific user
	rows, err := database.DB.Query("SELECT key FROM secrets WHERE user_id=$1", userID)
	if err != nil {
		http.Error(w, `{"error": "Failed to fetch keys"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var keys []string
	for rows.Next() {
		var key string
		rows.Scan(&key)
		keys = append(keys, key)
	}

	if keys == nil {
		keys = []string{}
	}

	json.NewEncoder(w).Encode(keys)
}
