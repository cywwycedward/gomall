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
