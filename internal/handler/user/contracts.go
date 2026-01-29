package user

import (
	"context"
	"github.com/aabbuukkaarr8/tshoroyNet/internal/service/user"
)

type Service interface {
	Register(ctx context.Context, user user.CreateUser) (*user.User, error)
	Login(ctx context.Context, email string, password string) (string, error)
}
