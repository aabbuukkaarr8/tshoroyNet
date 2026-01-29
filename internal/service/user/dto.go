package user

import (
	repositoryUser "github.com/aabbuukkaarr8/tshoroyNet/internal/repository/user"
	"github.com/google/uuid"
)

func (u *User) FillFromDB(dbu *repositoryUser.User) {
	u.ID = dbu.ID
	u.Username = dbu.Username
	u.Email = dbu.Email
	u.Password = dbu.Password
}

type CreateUser struct {
	Username string
	Email    string
	Password string
}
type User struct {
	ID       uuid.UUID
	Username string
	Email    string
	Password string
}
