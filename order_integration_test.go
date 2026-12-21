package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"gomall/internal/mysqlstore"
	"gomall/internal/order"
	"gomall/internal/product"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func newOrderTestUser(t *testing.T, db *gorm.DB) int64 {
	t.Helper()

	username := fmt.Sprintf("order_%d", time.Now().UnixNano())

	u := struct {
		ID           int64
		Username     string
		PasswordHash string
	}{
		Username:     username,
		PasswordHash: "integration-test-only",
	}

	require.NoError(t, db.Table("users").Create(&u).Error)

	t.Cleanup(func() {
		require.NoError(t, db.Exec(`
            DELETE oi
            FROM order_items oi
            JOIN orders o ON o.id = oi.order_id
            WHERE o.user_id = ?
        `, u.ID).Error)

		require.NoError(t, db.Exec(
			"DELETE FROM orders WHERE user_id = ?", u.ID,
		).Error)

		require.NoError(t, db.Exec(
			"DELETE FROM users WHERE id = ?", u.ID,
		).Error)
	})

	return u.ID
}

func newOrderTestProduct(
	t *testing.T,
	db *gorm.DB,
	stock int32,
) product.Product {
	t.Helper()

	p := product.Product{
		Name:  "Order Test Product",
		Price: 9900,
		Stock: stock,
	}

	require.NoError(t, db.Create(&p).Error)

	t.Cleanup(func() {
		require.NoError(t, db.Delete(&p).Error)
	})

	return p
}

func getOrderTestStock(
	t *testing.T,
	db *gorm.DB,
	id int64,
) int32 {
	t.Helper()

	var p product.Product

	require.NoError(t, db.First(&p, id).Error)

	return p.Stock
}

func TestOrderCreate(t *testing.T) {
	_, db := openIntegrationDB(t)

	service := order.NewService(
		mysqlstore.NewOrderRepository(db),
	)

	userID := newOrderTestUser(t, db)
	p := newOrderTestProduct(t, db, 10)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	o, err := service.Create(ctx, order.CreateInput{
		UserID: userID,
		Items: []order.CreateItem{
			{ProductID: p.ID, Quantity: 2},
			{ProductID: p.ID, Quantity: 1},
		},
	})

	require.NoError(t, err)
	require.Positive(t, o.ID)
	require.Equal(t, order.StatusPending, o.Status)
	require.EqualValues(t, 29700, o.TotalAmount)
	require.Len(t, o.Items, 1)
	require.EqualValues(t, 3, o.Items[0].Quantity)
	require.EqualValues(t, 7, getOrderTestStock(t, db, p.ID))

	var stored order.Order

	require.NoError(t, db.Table("orders").
		First(&stored, o.ID).Error)

	require.Equal(t, o.TotalAmount, stored.TotalAmount)

	var items []order.Item

	require.NoError(t, db.Table("order_items").
		Where("order_id = ?", o.ID).
		Find(&items).Error)

	require.Len(t, items, 1)
	require.EqualValues(t, 3, items[0].Quantity)
	require.EqualValues(t, 9900, items[0].UnitPrice)
}

func TestOrderRollback(t *testing.T) {
	_, db := openIntegrationDB(t)

	service := order.NewService(
		mysqlstore.NewOrderRepository(db),
	)

	userID := newOrderTestUser(t, db)

	p1 := newOrderTestProduct(t, db, 10)
	p2 := newOrderTestProduct(t, db, 0)

	require.Less(t, p1.ID, p2.ID)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	o, err := service.Create(ctx, order.CreateInput{
		UserID: userID,
		Items: []order.CreateItem{
			{ProductID: p1.ID, Quantity: 2},
			{ProductID: p2.ID, Quantity: 1},
		},
	})

	require.ErrorIs(t, err, order.ErrProductUnavailable)
	require.Nil(t, o)

	// 第一件商品扣减成功后，第二件商品库存不足。
	// 验证第一件商品的库存被事务恢复。
	require.EqualValues(t, 10, getOrderTestStock(t, db, p1.ID))
	require.EqualValues(t, 0, getOrderTestStock(t, db, p2.ID))

	var count int64

	require.NoError(t, db.Table("orders").
		Where("user_id = ?", userID).
		Count(&count).Error)

	require.Zero(t, count)
}

func TestOrderConcurrentStock(t *testing.T) {
	_, db := openIntegrationDB(t)

	service := order.NewService(
		mysqlstore.NewOrderRepository(db),
	)

	userID := newOrderTestUser(t, db)
	p := newOrderTestProduct(t, db, 5)

	const requests = 20

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	var wg sync.WaitGroup

	start := make(chan struct{})
	results := make(chan error, requests)

	for i := 0; i < requests; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			<-start

			_, err := service.Create(ctx, order.CreateInput{
				UserID: userID,
				Items: []order.CreateItem{
					{ProductID: p.ID, Quantity: 1},
				},
			})

			results <- err
		}()
	}

	close(start)

	wg.Wait()
	close(results)

	success := 0
	rejected := 0

	for err := range results {
		switch {
		case err == nil:
			success++

		case errors.Is(err, order.ErrProductUnavailable):
			rejected++

		default:
			t.Errorf("unexpected order error: %v", err)
		}
	}

	require.Equal(t, 5, success)
	require.Equal(t, 15, rejected)
	require.Zero(t, getOrderTestStock(t, db, p.ID))

	var count int64

	require.NoError(t, db.Table("orders").
		Where("user_id = ?", userID).
		Count(&count).Error)

	require.EqualValues(t, 5, count)
}
