package main

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gomall/internal/auth"
	"gomall/internal/httpapi"
)

func newRouter(
	products *httpapi.ProductHandler,
	users *httpapi.UserHandler,
	orders *httpapi.OrderHandler,
	tokens *auth.TokenManager,
	requireAdmin gin.HandlerFunc,
) *gin.Engine {
	router := gin.Default()

	router.GET("/health", healthHandler)

	userGroup := router.Group("/users")
	userGroup.POST("/validate", users.Validate)
	userGroup.POST("/register", users.Register)
	userGroup.POST("/login", users.Login)
	userGroup.GET("/me", httpapi.RequireAuth(tokens), users.Me)

	router.GET("/products/:id", products.Get)
	router.GET("/products", products.List)

	productAdmin := router.Group(
		"/products",
		httpapi.RequireAuth(tokens),
		requireAdmin,
	)

	productAdmin.POST("", products.Create)
	productAdmin.PUT("/:id", products.Update)
	productAdmin.DELETE("/:id", products.Delete)

	router.POST(
		"/orders",
		httpapi.RequireAuth(tokens),
		orders.Create,
	)

	return router
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "running",
	})
}
