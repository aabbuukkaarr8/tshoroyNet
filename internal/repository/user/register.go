package user

import (
	"context"
	"errors"
	"github.com/aabbuukkaarr8/tshoroyNet/internal/store"
	"github.com/google/uuid"
)

var (
	ErrEmailAlreadyExists = errors.New("email already exists")
)

func (r *Repository) Register(ctx context.Context, u *User) (*User, error) {
	returnedU := &User{}
	query := `INSERT INTO users(id, username,email, password)
         VALUES ($1, $2, $3, $4)
         RETURNING id, username, email, password`
	err := r.store.GetConn().QueryRowContext(ctx, query,
		uuid.New(),
		u.Username,
		u.Email,
		u.Password).Scan(&returnedU.ID, &returnedU.Username, &returnedU.Email, &returnedU.Password)
	if err != nil {
		err, _ := store.DBErrToErr(err)
		return nil, err
	}
	return returnedU, nil
}
