package mysqlstore

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"gomall/internal/user"
)

type UserRepository struct {
	db *gorm.DB
}

var _ user.Repository = (*UserRepository)(nil)

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(
	ctx context.Context,
	u *user.User,
) error {
	err := r.db.WithContext(ctx).Create(u).Error

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return user.ErrUsernameExists
	}
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

func (r *UserRepository) FindByUsername(
	ctx context.Context,
	username string,
) (user.User, error) {
	var u user.User

	err := r.db.WithContext(ctx).
		Where("username = ?", username).
		First(&u).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return user.User{}, user.ErrNotFound
	}
	if err != nil {
		return user.User{}, fmt.Errorf("find user by username: %w", err)
	}

	return u, nil
}

func (r *UserRepository) FindByID(
	ctx context.Context,
	id int64,
) (user.User, error) {
	var u user.User

	err := r.db.WithContext(ctx).
		First(&u, id).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return user.User{}, user.ErrNotFound
	}
	if err != nil {
		return user.User{}, fmt.Errorf("find user by ID: %w", err)
	}

	return u, nil
}
