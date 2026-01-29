package user

import (
	userservice "github.com/aabbuukkaarr8/tshoroyNet/internal/service/user"
)

func (u *CreateUser) ToSrv() userservice.CreateUser {
	return userservice.CreateUser{
		Username: u.Username,
		Password: u.Password,
		Email:    u.Email,
	}
}

func (u *ResponseUser) FillFromService(srv *userservice.User) {
	u.ID = srv.ID
	u.Username = srv.Username
}
