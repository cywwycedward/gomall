package product

import (
	"context"
	"errors"
)

var (
	ErrNotFound     = errors.New("product not found")
	ErrInvalidInput = errors.New("invalid product input")
)

// ListOptions describes product filtering, sorting and pagination.
type ListOptions struct {
	Page     int
	PageSize int
	Keyword  string
	MinPrice *int64
	MaxPrice *int64
	Sort     SortOrder
}

// Offset returns the number of records to skip.
// The pagination parameters must be validated before use.
func (opts ListOptions) Offset() int {
	return (opts.Page - 1) * opts.PageSize
}

// ListResult contains the requested page and the matching count.
type ListResult struct {
	Items []Product
	Total int64
}

type Repository interface {
	Create(ctx context.Context, p *Product) error

	// FindByID returns an error matching ErrNotFound
	// when the product does not exist.
	FindByID(ctx context.Context, id int64) (Product, error)

	// Update replaces editable fields of an existing product.
	// It returns an error matching ErrNotFound when absent.
	Update(ctx context.Context, id int64, input Input) error

	// Delete removes an existing product.
	// It returns an error matching ErrNotFound when absent.
	Delete(ctx context.Context, id int64) error

	// List returns a page and the total number of matching products.
	// An empty result is not an error.
	List(ctx context.Context, opts ListOptions) (ListResult, error)
}
