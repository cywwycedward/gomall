package product

import "errors"

var (
	ErrNotFound     = errors.New("product not found")
	ErrInvalidInput = errors.New("invalid product input")
)

type Product struct {
	ID    int64  `gorm:"primaryKey"`
	Name  string `gorm:"size:128;not null"`
	Price int64  `gorm:"not null"`
	Stock int32  `gorm:"not null"`
}

func (Product) TableName() string {
	return "products"
}

type Input struct {
	Name  string
	Price int64
	Stock int32
}

type SortOrder string

const (
	SortIDDesc    SortOrder = "id_desc"
	SortPriceAsc  SortOrder = "price_asc"
	SortPriceDesc SortOrder = "price_desc"
)

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPage         = 10000
	MaxPageSize     = 100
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
