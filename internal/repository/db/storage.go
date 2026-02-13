package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/bissquit/loyalty-system-task/internal/repository"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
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
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err = s.pool.QueryRow(ctx,
		"SELECT id, login, password_hash FROM users WHERE login = $1",
		login,
	).Scan(&user.ID, &user.Login, &user.PasswordHash)

	if err == nil {
		return user, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return repository.User{}, repository.ErrUserNotFound
	}

	s.logger.Error("get user by login error", "err", err, "login", login)
	return repository.User{}, err
}
