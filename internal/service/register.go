package user

import (
	"context"
	repositoryUser "github.com/aabbuukkaarr8/tshoroyNet/internal/repository/user"
	"golang.org/x/crypto/bcrypt"
)

func (s *Service) Register(ctx context.Context, input CreateUser) (*User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	toDB := repositoryUser.User{
		Username: input.Username,
		Email:    input.Email,
		Password: string(hashedPassword),
	}

	created, err := s.repository.Register(ctx, &toDB)
	if err != nil {
		return nil, err
	}

	fromDB := &User{}
	fromDB.FillFromDB(created)

	return fromDB, nil
}
