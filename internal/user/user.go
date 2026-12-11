package user

import (
	"errors"
	"time"
)

type User struct {
	ID           int64  `gorm:"primaryKey"`
	Username     string `gorm:"size:32;not null;uniqueIndex:uk_users_username"`
	PasswordHash string `gorm:"size:255;not null" json:"-"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (User) TableName() string {
	return "users"
}

var (
	ErrUsernameExists     = errors.New("username already exists")
	ErrNotFound           = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidInput       = errors.New("invalid input")
)
