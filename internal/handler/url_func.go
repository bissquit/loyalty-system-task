package handler

import (
	"log"
	"log/slog"
	"net/http"

	"github.com/bissquit/loyalty-system-task/internal/repository"
)

type Handlers struct {
	storage   repository.LoyaltyRepository
	logger    *slog.Logger
	jwtSecret []byte
}

func NewHandlers(storage repository.LoyaltyRepository, logger *slog.Logger, jwtSecret []byte) *Handlers {
	return &Handlers{
		storage:   storage,
		logger:    logger,
		jwtSecret: jwtSecret,
	}
}

func BadRequest(w http.ResponseWriter, message string) {
	log.Printf("bad request: %s", message)
	http.Error(w, message, http.StatusBadRequest)
}
