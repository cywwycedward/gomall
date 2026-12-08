package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func newRouter(findProduct productFinder) *gin.Engine {
	router := gin.Default()
	router.GET("/health", healthHandler)
	router.GET("/products/:id", productHandler(findProduct))
	router.POST("/users/validate", validateRegisterHandler)
	return router
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "running",
	})
}
