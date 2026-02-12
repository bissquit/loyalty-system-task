package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/bissquit/loyalty-system-task/internal/repository"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PGStorage struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
}

func NewDBStorage(p *pgxpool.Pool, l *slog.Logger) *PGStorage {
	return &PGStorage{
		pool:   p,
		logger: l,
	}
}

func (s *PGStorage) CreateUser(login, passwordHash string) (id string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err = s.pool.QueryRow(ctx,
		"INSERT INTO users (login, password_hash) VALUES ($1, $2) RETURNING id",
		login, passwordHash,
	).Scan(&id)

	if err == nil {
		return id, nil
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return "", fmt.Errorf("%w: %s", repository.ErrUserAlreadyExists, login)
	}

	s.logger.Error("create user error", "err", err)
	return "", err
}

func (s *PGStorage) GetUserByLogin(login string) (user repository.User, err error) {
	return repository.User{}, nil
}
