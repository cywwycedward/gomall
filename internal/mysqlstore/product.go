package mysqlstore

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"gomall/internal/product"
)

type ProductRepository struct {
	db *gorm.DB
}

var _ product.Repository = (*ProductRepository)(nil)

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(
	ctx context.Context,
	p *product.Product,
) error {
	if err := r.db.WithContext(ctx).Create(p).Error; err != nil {
		return fmt.Errorf("create product: %w", err)
	}

	return nil
}

func (r *ProductRepository) FindByID(
	ctx context.Context,
	id int64,
) (product.Product, error) {
	var p product.Product

	err := r.db.WithContext(ctx).
		First(&p, id).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return product.Product{}, product.ErrNotFound
	}

	if err != nil {
		return product.Product{},
			fmt.Errorf("find product %d: %w", id, err)
	}

	return p, nil
}

func (r *ProductRepository) Update(
	ctx context.Context,
	id int64,
	input product.Input,
) error {
	result := r.db.WithContext(ctx).
		Model(&product.Product{}).
		Where("id = ?", id).
		Select("Name", "Price", "Stock").
		Updates(product.Product{
			Name:  input.Name,
			Price: input.Price,
			Stock: input.Stock,
		})

	if result.Error != nil {
		return fmt.Errorf("update product %d: %w",
			id, result.Error)
	}

	// Requires clientFoundRows=true in the MySQL DSN.
	if result.RowsAffected == 0 {
		return product.ErrNotFound
	}

	return nil
}

func (r *ProductRepository) Delete(
	ctx context.Context,
	id int64,
) error {
	result := r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&product.Product{})

	if result.Error != nil {
		return fmt.Errorf("delete product %d: %w",
			id, result.Error)
	}

	if result.RowsAffected == 0 {
		return product.ErrNotFound
	}

	return nil
}
