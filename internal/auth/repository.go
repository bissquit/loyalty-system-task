package auth

type user struct {
	ID       string
	Login    string
	Password string
}
type UserRepository interface {
	CreateUser(login, password string) (id int32, err error)
	GetUserByLogin(login string) (id int32, err error)
}
