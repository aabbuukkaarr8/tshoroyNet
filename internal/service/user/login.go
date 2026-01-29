package user

import (
	"context"
	"errors"
	"fmt"
	token2 "github.com/aabbuukkaarr8/tshoroyNet/pkg/token"
	"golang.org/x/crypto/bcrypt"
)

func (s *Service) Login(ctx context.Context, email string, password string) (string, error) {
	repoUser, err := s.repository.GetByEmail(ctx, email)
	if err != nil {
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(repoUser.Password), []byte(password)); err != nil {
		return "", fmt.Errorf("wrong password")
	}
	token, err := token2.GenerateJWT(repoUser.ID, repoUser.Email, repoUser.Password)

	if err != nil {
		return "", errors.New("error generating token")
	}
	return token, nil
}
