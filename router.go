package main

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gomall/internal/auth"
	"gomall/internal/httpapi"
)

func newRouter(
	findProduct productFinder,
	users *httpapi.UserHandler,
	tokens *auth.TokenManager,
) *gin.Engine {
	router := gin.Default()

	router.GET("/health", healthHandler)
	router.GET("/products/:id", productHandler(findProduct))

	group := router.Group("/users")
	group.POST("/validate", users.Validate)
	group.POST("/register", users.Register)
	group.POST("/login", users.Login)

	group.GET("/me",
		httpapi.RequireAuth(tokens),
		users.Me,
	)

	return router
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "running",
	})
}
