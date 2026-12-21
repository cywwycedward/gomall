package order

import (
	"context"
	"fmt"
	"math"
	"slices"
)

const (
	maxOrderItems = 100
	maxQuantity   = 1000
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(
	ctx context.Context,
	input CreateInput,
) (*Order, error) {
	items, err := normalizeItems(input)
	if err != nil {
		return nil, err
	}

	o := &Order{
		UserID: input.UserID,
		Status: StatusPending,
		Items:  make([]Item, 0, len(items)),
	}

	err = s.repo.WithinTx(
		ctx,
		func(tx TxRepository) error {
			for _, item := range items {
				snapshot, err := tx.DeductStock(
					ctx,
					item.ProductID,
					item.Quantity,
				)
				if err != nil {
					return fmt.Errorf(
						"deduct product %d: %w",
						item.ProductID,
						err,
					)
				}

				quantity := int64(snapshot.Quantity)

				if snapshot.UnitPrice < 0 ||
					snapshot.UnitPrice > math.MaxInt64/quantity {
					return ErrInvalidInput
				}

				amount := snapshot.UnitPrice * quantity

				if o.TotalAmount > math.MaxInt64-amount {
					return ErrInvalidInput
				}

				o.TotalAmount += amount
				o.Items = append(o.Items, snapshot)
			}

			return tx.Create(ctx, o)
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	return o, nil
}

func normalizeItems(input CreateInput) ([]CreateItem, error) {
	if input.UserID <= 0 ||
		len(input.Items) == 0 ||
		len(input.Items) > maxOrderItems {
		return nil, ErrInvalidInput
	}

	quantities := make(map[int64]int32, len(input.Items))

	for _, item := range input.Items {
		if item.ProductID <= 0 ||
			item.Quantity <= 0 ||
			item.Quantity > maxQuantity {
			return nil, ErrInvalidInput
		}

		total := quantities[item.ProductID] + item.Quantity

		if total > maxQuantity {
			return nil, ErrInvalidInput
		}

		quantities[item.ProductID] = total
	}

	items := make([]CreateItem, 0, len(quantities))

	for id, quantity := range quantities {
		items = append(items, CreateItem{
			ProductID: id,
			Quantity:  quantity,
		})
	}

	slices.SortFunc(items, func(a, b CreateItem) int {
		switch {
		case a.ProductID < b.ProductID:
			return -1
		case a.ProductID > b.ProductID:
			return 1
		default:
			return 0
		}
	})

	return items, nil
}
