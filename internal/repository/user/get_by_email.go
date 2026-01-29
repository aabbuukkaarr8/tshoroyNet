package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/aabbuukkaarr8/tshoroyNet/internal/store"
)

func (r *Repository) GetByEmail(ctx context.Context, email string) (*User, error) {
	query := `SELECT * FROM users WHERE email = $1`
	u := &User{}
	err := r.store.GetConn().QueryRowContext(ctx, query, email).Scan(&u.ID, &u.Username, &u.Email, &u.Password)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, store.ErrNotFound // ← 404 Not Found
		}
		// Другие ошибки БД (connection, syntax)
		customErr, ok := store.DBErrToErr(err)
		if ok {
			return nil, customErr
		}
		return nil, fmt.Errorf("find user by email: %w", err)
	}
	return u, nil
}
