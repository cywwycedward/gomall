package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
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

type userCreator func(ctx context.Context, user *User) error

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=32,alphanum"`
	Password string `json:"password" binding:"required,min=8,max=64"`
}

type UserResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

var ErrUsernameExists = errors.New(
	"username already exists",
)

func createUser(ctx context.Context, db *gorm.DB, user *User) error {
	err := db.WithContext(ctx).Create(user).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrUsernameExists
	}
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func validateRegisterHandler(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "validated"})
}

func registerHandler(create userCreator) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(
			c.Writer,
			c.Request.Body,
			8<<10,
		)
		var req RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}
		if len(req.Password) > maxPasswordLength {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
			return
		}
		passwordHash, err := hashPassword(req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}
		user := &User{
			Username:     req.Username,
			PasswordHash: passwordHash,
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := create(ctx, user); err != nil {
			if errors.Is(err, ErrUsernameExists) {
				c.JSON(http.StatusConflict, gin.H{"error": "Username already exists"})
				return
			}
			log.Printf("register user failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			return
		}
		userResp := UserResponse{
			ID:       user.ID,
			Username: user.Username,
		}
		c.JSON(http.StatusCreated, userResp)

	}
}
