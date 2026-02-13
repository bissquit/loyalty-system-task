package repository

import "errors"

var (
	ErrUserAlreadyExists = errors.New("User already exists")
	ErrUserNotFound      = errors.New("User not found")
)

type User struct {
	ID           string
	Login        string
	PasswordHash string
}

type LoyaltyRepository interface {
	CreateUser(login, passwordHash string) (id string, err error)
	GetUserByLogin(login string) (user User, err error)
}
