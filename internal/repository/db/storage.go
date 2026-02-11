package db

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type PGStorage struct {
	pool *pgxpool.Pool
}

func NewDBStorage(p *pgxpool.Pool) *PGStorage {
	return &PGStorage{
		pool: p,
	}
}
