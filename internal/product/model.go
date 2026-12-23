package product

import "gorm.io/gorm"

type Product struct {
	ID        int64          `gorm:"primaryKey"`
	Name      string         `gorm:"size:128;not null"`
	Price     int64          `gorm:"not null"`
	Stock     int32          `gorm:"not null"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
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
