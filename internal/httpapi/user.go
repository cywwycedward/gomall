package httpapi

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"gomall/internal/user"
)

type UserHandler struct {
	service *user.Service
}

func NewUserHandler(service *user.Service) *UserHandler {
	return &UserHandler{service: service}
}

type CredentialsRequest struct {
	Username string `json:"username" binding:"required,min=3,max=32,alphanum"`
	Password string `json:"password" binding:"required,min=8,max=64"`
}

type UserResponse struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

type LoginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

func shouldBindCredentials(
	c *gin.Context,
) (CredentialsRequest, error) {
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		8<<10,
	)

	var req CredentialsRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		return CredentialsRequest{}, err
	}
	if len(req.Password) > user.MaxPasswordBytes {
		return CredentialsRequest{}, user.ErrInvalidInput
	}

	return req, nil
}

func (h *UserHandler) Login(c *gin.Context) {
	req, err := shouldBindCredentials(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	ctx, cancel := context.WithTimeout(
		c.Request.Context(),
		2*time.Second,
	)
	defer cancel()

	token, err := h.service.Login(
		ctx,
		req.Username,
		req.Password,
	)

	if errors.Is(err, user.ErrInvalidCredentials) {
		c.Header("WWW-Authenticate", "Bearer")
		c.JSON(
			http.StatusUnauthorized,
			gin.H{"error": "Invalid credentials"},
		)
		return
	}

	if err != nil {
		log.Printf("login: %v", err)
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": "Internal server error"},
		)
		return
	}

	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, LoginResponse{
		AccessToken: token,
		TokenType:   "Bearer",
	})
}

func (h *UserHandler) Validate(c *gin.Context) {
	_, err := shouldBindCredentials(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "validated",
	})
}

func (h *UserHandler) Register(c *gin.Context) {
	req, err := shouldBindCredentials(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	ctx, cancel := context.WithTimeout(
		c.Request.Context(),
		2*time.Second,
	)
	defer cancel()

	newUser, err := h.service.Register(
		ctx,
		req.Username,
		req.Password,
	)

	if errors.Is(err, user.ErrInvalidInput) {
		c.JSON(
			http.StatusBadRequest,
			gin.H{"error": "Invalid request"},
		)
		return
	}
	if errors.Is(err, user.ErrUsernameExists) {
		c.JSON(
			http.StatusConflict,
			gin.H{"error": "Username already exists"},
		)
		return
	}
	if err != nil {
		log.Printf("register: %v", err)
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": "Internal server error"},
		)
		return
	}

	c.JSON(http.StatusCreated, UserResponse{
		ID:       newUser.ID,
		Username: newUser.Username,
	})
}

func (h *UserHandler) Me(c *gin.Context) {
	id, ok := currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	ctx, cancel := context.WithTimeout(
		c.Request.Context(),
		2*time.Second,
	)
	defer cancel()

	u, err := h.service.Get(
		ctx,
		id,
	)

	if errors.Is(err, user.ErrNotFound) {
		c.Header("WWW-Authenticate", "Bearer")
		c.JSON(
			http.StatusUnauthorized,
			gin.H{"error": "Unauthorized"},
		)
		return
	}
	if err != nil {
		log.Printf("me: %v", err)
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": "Internal server error"},
		)
		return
	}
	c.JSON(http.StatusOK, UserResponse{
		ID:       u.ID,
		Username: u.Username,
	})
}
