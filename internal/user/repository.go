package user

import (
	"context"
	"errors"
)

var (
	ErrUsernameExists     = errors.New("username already exists")
	ErrNotFound           = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidInput       = errors.New("invalid input")
)

type Repository interface {
	// Create inserts a new user.
	// It returns an error matching ErrUsernameExists
	// if the username is already taken.
	Create(ctx context.Context, u *User) error

	// FindByUsername returns the user with the given
	// username, or an error matching ErrNotFound.
	FindByUsername(
		ctx context.Context,
		username string,
	) (User, error)

	// FindByID returns the user with the given ID,
	// or an error matching ErrNotFound.
	FindByID(
		ctx context.Context,
		id int64,
	) (User, error)
}
