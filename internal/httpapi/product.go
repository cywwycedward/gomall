package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"gomall/internal/product"
)

type ProductHandler struct {
	service *product.Service
}

func NewProductHandler(service *product.Service) *ProductHandler {
	return &ProductHandler{service: service}
}

type ProductRequest struct {
	Name  string `json:"name" binding:"required,max=128"`
	Price *int64 `json:"price" binding:"required,gte=0"`
	Stock *int32 `json:"stock" binding:"required,gte=0"`
}

type ProductResponse struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Price int64  `json:"price"`
	Stock int32  `json:"stock"`
}

func toProductResponse(p product.Product) ProductResponse {
	return ProductResponse{
		ID:    p.ID,
		Name:  p.Name,
		Price: p.Price,
		Stock: p.Stock,
	}
}

func shouldBindProduct(c *gin.Context) (product.Input, error) {
	c.Request.Body = http.MaxBytesReader(
		c.Writer, c.Request.Body, 8<<10,
	)

	var req ProductRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		return product.Input{}, err
	}

	return product.Input{
		Name:  req.Name,
		Price: *req.Price,
		Stock: *req.Stock,
	}, nil
}

func parseProductID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, product.ErrInvalidInput
	}

	return id, nil
}

func writeProductError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, product.ErrInvalidInput):
		c.JSON(http.StatusBadRequest,
			gin.H{"error": "Invalid request"})

	case errors.Is(err, product.ErrNotFound):
		c.JSON(http.StatusNotFound,
			gin.H{"error": "Product not found"})

	default:
		log.Printf("product request: %v", err)
		c.JSON(http.StatusInternalServerError,
			gin.H{"error": "Internal server error"})
	}
}

func (h *ProductHandler) Create(c *gin.Context) {
	input, err := shouldBindProduct(c)
	if err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{"error": "Invalid request"})
		return
	}

	ctx, cancel := context.WithTimeout(
		c.Request.Context(), 2*time.Second,
	)
	defer cancel()

	p, err := h.service.Create(ctx, input)
	if err != nil {
		writeProductError(c, err)
		return
	}

	c.Header("Location", fmt.Sprintf("/products/%d", p.ID))
	c.JSON(http.StatusCreated, toProductResponse(p))
}

func (h *ProductHandler) Get(c *gin.Context) {
	id, err := parseProductID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{"error": "Invalid product ID"})
		return
	}

	ctx, cancel := context.WithTimeout(
		c.Request.Context(), 2*time.Second,
	)
	defer cancel()

	p, err := h.service.Get(ctx, id)
	if err != nil {
		writeProductError(c, err)
		return
	}

	c.JSON(http.StatusOK, toProductResponse(p))
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, err := parseProductID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{"error": "Invalid product ID"})
		return
	}
	input, err := shouldBindProduct(c)
	if err != nil {
		c.JSON(http.StatusBadRequest,
			gin.H{"error": "Invalid request"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := h.service.Update(ctx, id, input); err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	id, err := parseProductID(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := h.service.Delete(ctx, id); err != nil {
		writeProductError(c, err)
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
