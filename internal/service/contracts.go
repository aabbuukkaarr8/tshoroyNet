package user

import (
	"context"
	repositoryUser "github.com/aabbuukkaarr8/tshoroyNet/internal/repository/user"
)

type Repository interface {
	Register(ctx context.Context, u *repositoryUser.User) (*repositoryUser.User, error)
}
