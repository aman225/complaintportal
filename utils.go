package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// GenerateSecretCode creates a unique code for users
func GenerateSecretCode() string {
	b := make([]byte, 8)
	_, err := rand.Read(b)
	if err != nil {
		return fmt.Sprintf("secret-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// WriteJSON standard response helper
func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// WriteError standard error helper
func WriteError(w http.ResponseWriter, status int, msg string) {
	WriteJSON(w, status, map[string]string{"error": msg})
}

// Extract user from request using X-Secret-Code
func getUserFromRequest(r *http.Request) (*User, error) {
	secret := r.Header.Get("X-Secret-Code")
	if secret == "" {
		return nil, fmt.Errorf("missing secret code")
	}
	return store.FindUserBySecret(secret)
}
