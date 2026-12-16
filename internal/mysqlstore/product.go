package mysqlstore

import (
	"context"
	"errors"
	"fmt"
	"strings"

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

func containsPattern(keyword string) string {
	escaped := strings.NewReplacer(
		"!", "!!",
		"%", "!%",
		"_", "!_",
	).Replace(keyword)

	return "%" + escaped + "%"
}

func (r *ProductRepository) filteredQuery(
	ctx context.Context,
	opts product.ListOptions,
) *gorm.DB {
	query := r.db.WithContext(ctx).
		Model(&product.Product{})

	if opts.Keyword != "" {
		query = query.Where(
			"name LIKE ? ESCAPE '!'",
			containsPattern(opts.Keyword),
		)
	}

	if opts.MinPrice != nil {
		query = query.Where(
			"price >= ?", *opts.MinPrice,
		)
	}

	if opts.MaxPrice != nil {
		query = query.Where(
			"price <= ?", *opts.MaxPrice,
		)
	}

	return query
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

func (r *ProductRepository) List(
	ctx context.Context,
	opts product.ListOptions,
) (product.ListResult, error) {
	var order string

	switch opts.Sort {
	case product.SortIDDesc:
		order = "id DESC"

	case product.SortPriceAsc:
		order = "price ASC, id ASC"

	case product.SortPriceDesc:
		order = "price DESC, id DESC"

	default:
		return product.ListResult{}, product.ErrInvalidInput
	}

	var total int64

	if err := r.filteredQuery(ctx, opts).
		Count(&total).Error; err != nil {
		return product.ListResult{},
			fmt.Errorf("count products: %w", err)
	}

	var items []product.Product

	if err := r.filteredQuery(ctx, opts).
		Order(order).
		Limit(opts.PageSize).
		Offset(opts.Offset()).
		Find(&items).Error; err != nil {
		return product.ListResult{},
			fmt.Errorf("list products: %w", err)
	}

	return product.ListResult{
		Items: items,
		Total: total,
	}, nil
}
