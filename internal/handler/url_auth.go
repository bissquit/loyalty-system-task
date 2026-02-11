package handler

import (
	"encoding/json"
	"net/http"

	"github.com/bissquit/loyalty-system-task/internal/auth/jwt"
)

type user struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func loginHandler(secret []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var userItem *user

		json.NewDecoder(r.Body).Decode(&userItem)

		// Проверка credentials (заглушка)
		if userItem.Login != "user@example.com" || userItem.Password != "password" {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}

		token, err := jwt.GenerateToken(userItem.Login, secret)
		if err != nil {
			http.Error(w, "error generating token", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"token": token,
		})
	}
}
