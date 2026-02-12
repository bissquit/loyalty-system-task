package handler

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"

	"github.com/bissquit/loyalty-system-task/internal/auth/jwt"
	"github.com/bissquit/loyalty-system-task/internal/password"
	"github.com/bissquit/loyalty-system-task/internal/repository"
)

type user struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	// check request headers
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	defer r.Body.Close()
	if err != nil {
		BadRequest(w, "wrong Content-Type")
		return
	}
	if mediaType != "application/json" {
		BadRequest(w, "Content-Type must be application/json")
		return
	}

	// get login/password
	var userItem *user
	if err := json.NewDecoder(r.Body).Decode(&userItem); err != nil {
		h.logger.Error("decode user error", "err", err)
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	if userItem.Login == "" || userItem.Password == "" {
		http.Error(w, "login and password required", http.StatusBadRequest)
		return
	}

	passwordHash, err := password.Hash(userItem.Password)
	if err != nil {
		h.logger.Error("error while hashing password", "error", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	_, err = h.storage.CreateUser(userItem.Login, passwordHash)
	if err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			http.Error(w, http.StatusText(http.StatusConflict), http.StatusConflict)
			return
		}
		h.logger.Error("create user error", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	// generate token
	token, err := jwt.GenerateToken(userItem.Login, h.jwtSecret)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"token": token}); err != nil {
		h.logger.Error("error encoding token", "error", err)
		// do nothing, headers are already sent
		return
	}

}
