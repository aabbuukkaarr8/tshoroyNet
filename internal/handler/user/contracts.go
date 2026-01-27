package user

import (
	"context"
	user "github.com/aabbuukkaarr8/tshoroyNet/internal/service"
)

type Service interface {
	Register(ctx context.Context, user user.CreateUser) (*user.User, error)
}
