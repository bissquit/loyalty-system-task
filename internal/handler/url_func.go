package handler

import (
	"log/slog"

	"github.com/bissquit/loyalty-system-task/internal/repository"
)

type Handlers struct {
	storage   repository.URLRepository
	logger    *slog.Logger
	jwtSecret []byte
}

func NewHandlers(storage repository.URLRepository, logger *slog.Logger, jwtSecret []byte) *Handlers {
	return &Handlers{
		storage:   storage,
		logger:    logger,
		jwtSecret: jwtSecret,
	}
}
