package order

import (
	"context"
	"errors"
)

var (
	ErrInvalidInput = errors.New("invalid order input")

	ErrProductUnavailable = errors.New(
		"product unavailable or insufficient stock",
	)

	ErrUserNotFound  = errors.New("user not found")
	ErrInvalidStatus = errors.New("invalid order status")
)

type Repository interface {
	WithinTx(
		ctx context.Context,
		fn func(tx TxRepository) error,
	) error
}

type TxRepository interface {
	DeductStock(
		ctx context.Context,
		productID int64,
		quantity int32,
	) (Item, error)

	Create(
		ctx context.Context,
		order *Order,
	) error
}
