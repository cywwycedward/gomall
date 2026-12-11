package user

import (
	"context"
	"errors"
	"fmt"

	"gomall/internal/auth"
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

type Service struct {
	repo   Repository
	tokens *auth.TokenManager
}

func NewService(
	repo Repository,
	tokens *auth.TokenManager,
) *Service {
	return &Service{
		repo:   repo,
		tokens: tokens,
	}
}

// Register creates a new user.
//
// It returns an error matching ErrInvalidInput
// if the password exceeds the supported byte limit,
// or ErrUsernameExists if the username is already taken.
//
// Other errors indicate internal failures.
func (s *Service) Register(
	ctx context.Context,
	username, password string,
) (User, error) {
	if len(password) > MaxPasswordBytes {
		return User{}, ErrInvalidInput
	}

	hash, err := hashPassword(password)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}

	u := User{
		Username:     username,
		PasswordHash: hash,
	}

	if err := s.repo.Create(ctx, &u); err != nil {
		return User{}, err
	}

	return u, nil
}

func (s *Service) Login(
	ctx context.Context,
	username, password string,
) (string, error) {
	u, err := s.repo.FindByUsername(ctx, username)

	if errors.Is(err, ErrNotFound) {
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}

	if !verifyPassword(u.PasswordHash, password) {
		return "", ErrInvalidCredentials
	}

	token, err := s.tokens.Issue(u.ID)
	if err != nil {
		return "", fmt.Errorf("issue access token: %w", err)
	}

	return token, nil
}

func (s *Service) Get(
	ctx context.Context,
	id int64,
) (User, error) {
	return s.repo.FindByID(ctx, id)
}
