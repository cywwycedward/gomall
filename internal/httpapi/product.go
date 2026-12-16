package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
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

type ProductListResponse struct {
	Items    []ProductResponse `json:"items"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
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

func queryInt(
	values url.Values,
	key string,
	fallback int,
) (int, error) {
	if !values.Has(key) {
		return fallback, nil
	}

	return strconv.Atoi(values.Get(key))
}

func optionalQueryInt64(
	values url.Values,
	key string,
) (*int64, error) {
	if !values.Has(key) {
		return nil, nil
	}

	value, err := strconv.ParseInt(
		values.Get(key), 10, 64,
	)
	if err != nil {
		return nil, err
	}

	return &value, nil
}

func parseProductListOptions(
	c *gin.Context,
) (product.ListOptions, error) {
	values, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		return product.ListOptions{}, product.ErrInvalidInput
	}

	for _, key := range []string{
		"page", "page_size", "keyword",
		"min_price", "max_price", "sort",
	} {
		if len(values[key]) > 1 {
			return product.ListOptions{}, product.ErrInvalidInput
		}
	}

	page, err := queryInt(
		values, "page", product.DefaultPage,
	)
	if err != nil {
		return product.ListOptions{}, product.ErrInvalidInput
	}

	pageSize, err := queryInt(
		values, "page_size", product.DefaultPageSize,
	)
	if err != nil {
		return product.ListOptions{}, product.ErrInvalidInput
	}

	minPrice, err := optionalQueryInt64(values, "min_price")
	if err != nil {
		return product.ListOptions{}, product.ErrInvalidInput
	}

	maxPrice, err := optionalQueryInt64(values, "max_price")
	if err != nil {
		return product.ListOptions{}, product.ErrInvalidInput
	}

	order := product.SortIDDesc
	if values.Has("sort") {
		order = product.SortOrder(values.Get("sort"))
	}

	return product.ListOptions{
		Page:     page,
		PageSize: pageSize,
		Keyword:  values.Get("keyword"),
		MinPrice: minPrice,
		MaxPrice: maxPrice,
		Sort:     order,
	}, nil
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

func (h *ProductHandler) List(c *gin.Context) {
	opt, err := parseProductListOptions(c)
	if errors.Is(err, product.ErrInvalidInput) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	if err != nil {
		log.Printf("product list: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	listRes, err := h.service.List(ctx, opt)
	if err != nil {
		writeProductError(c, err)
		return
	}
	listResponse := ProductListResponse{
		Items:    make([]ProductResponse, len(listRes.Items)),
		Total:    listRes.Total,
		Page:     opt.Page,
		PageSize: opt.PageSize,
	}
	for i, p := range listRes.Items {
		listResponse.Items[i] = toProductResponse(p)
	}
	c.JSON(http.StatusOK, listResponse)
}
