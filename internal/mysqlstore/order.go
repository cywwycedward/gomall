package mysqlstore

import (
	"context"
	"errors"
	"fmt"

	"gomall/internal/order"
	"gomall/internal/product"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) WithinTx(
	ctx context.Context,
	fn func(tx order.TxRepository) error,
) error {
	return r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			return fn(&orderTxRepository{db: tx})
		},
	)
}

type orderTxRepository struct {
	db *gorm.DB
}

func (r *orderTxRepository) DeductStock(
	ctx context.Context,
	productID int64,
	quantity int32,
) (order.Item, error) {
	if productID <= 0 || quantity <= 0 {
		return order.Item{}, order.ErrInvalidInput
	}

	result := r.db.WithContext(ctx).
		Model(&product.Product{}).
		Where("id = ? AND stock >= ?", productID, quantity).
		Update("stock", gorm.Expr("stock - ?", quantity))

	if result.Error != nil {
		return order.Item{}, result.Error
	}

	if result.RowsAffected == 0 {
		return order.Item{}, order.ErrProductUnavailable
	}

	var p product.Product

	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Select("id", "name", "price").
		Where("id = ?", productID).
		Take(&p).Error
	if err != nil {
		return order.Item{}, err
	}

	return order.Item{
		ProductID:   p.ID,
		ProductName: p.Name,
		UnitPrice:   p.Price,
		Quantity:    quantity,
	}, nil
}

func (r *orderTxRepository) Create(
	ctx context.Context,
	o *order.Order,
) error {
	var userID int64

	err := r.db.WithContext(ctx).
		Table("users").
		Select("id").
		Where("id = ?", o.UserID).
		Take(&userID).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return order.ErrUserNotFound
	}

	if err != nil {
		return fmt.Errorf("check order user: %w", err)
	}

	if err := r.db.WithContext(ctx).
		Table("orders").
		Create(o).Error; err != nil {
		return fmt.Errorf("insert order: %w", err)
	}

	for i := range o.Items {
		o.Items[i].OrderID = o.ID
	}

	if err := r.db.WithContext(ctx).
		Table("order_items").
		Create(&o.Items).Error; err != nil {
		return fmt.Errorf("insert order items: %w", err)
	}

	return nil
}

var _ order.Repository = (*OrderRepository)(nil)
var _ order.TxRepository = (*orderTxRepository)(nil)
