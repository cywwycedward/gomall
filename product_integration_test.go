package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"gomall/internal/mysqlstore"
	"gomall/internal/product"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestProductCRUDIntegration(t *testing.T) {
	sqlDB, db := openIntegrationDB(t)

	repo := mysqlstore.NewProductRepository(db)
	service := product.NewService(repo)

	ctx, cancel := context.WithTimeout(
		context.Background(), 10*time.Second,
	)
	defer cancel()

	// 1. 创建商品
	p, err := service.Create(ctx, product.Input{
		Name:  "Test Keyboard",
		Price: 29900,
		Stock: 10,
	})

	require.NoError(t, err)
	require.Positive(t, p.ID)

	t.Cleanup(func() {
		_, err := sqlDB.Exec(
			"DELETE FROM products WHERE id = ?", p.ID,
		)
		require.NoError(t, err)
	})

	// 2. 查询商品
	got, err := service.Get(ctx, p.ID)
	require.NoError(t, err)
	require.Equal(t, p, got)

	// 3. 更新零值字段
	input := product.Input{
		Name:  "Test Keyboard",
		Price: 0,
		Stock: 0,
	}

	require.NoError(t, service.Update(ctx, p.ID, input))

	got, err = service.Get(ctx, p.ID)
	require.NoError(t, err)
	require.Equal(t, input.Name, got.Name)
	require.Zero(t, got.Price)
	require.Zero(t, got.Stock)

	// 4. 相同数据重复更新，不应返回 ErrNotFound
	require.NoError(t, service.Update(ctx, p.ID, input))

	// 5. 删除商品
	require.NoError(t, service.Delete(ctx, p.ID))

	// 6. 查询已经删除的商品
	_, err = service.Get(ctx, p.ID)
	require.ErrorIs(t, err, product.ErrNotFound)

	// 7. 更新已经删除的商品
	require.ErrorIs(
		t,
		service.Update(ctx, p.ID, input),
		product.ErrNotFound,
	)

	// 8. 重复删除
	require.ErrorIs(
		t,
		service.Delete(ctx, p.ID),
		product.ErrNotFound,
	)
}

func TestProductListIntegration(t *testing.T) {
	sqlDB, db := openIntegrationDB(t)

	service := product.NewService(
		mysqlstore.NewProductRepository(db),
	)

	ctx, cancel := context.WithTimeout(
		context.Background(), 10*time.Second,
	)
	defer cancel()

	// 生成独立的测试商品名称前缀。
	var random [8]byte
	_, err := rand.Read(random[:])
	require.NoError(t, err)

	prefix := "ListTest" + hex.EncodeToString(random[:])

	inputs := []product.Input{
		{Name: prefix + " Mouse", Price: 0, Stock: 10},
		{Name: prefix + "% Mouse", Price: 100, Stock: 10},
		{Name: prefix + " Keyboard", Price: 100, Stock: 20},
	}

	created := make([]product.Product, 0, len(inputs))

	for _, input := range inputs {
		p, err := service.Create(ctx, input)
		require.NoError(t, err)

		created = append(created, p)

		id := p.ID
		t.Cleanup(func() {
			_, err := sqlDB.Exec(
				"DELETE FROM products WHERE id = ?", id,
			)
			require.NoError(t, err)
		})
	}

	opts := product.ListOptions{
		Page:     1,
		PageSize: 2,
		Keyword:  prefix,
		Sort:     product.SortPriceAsc,
	}

	// 第一页、总数、价格排序及 ID 次级排序。
	result, err := service.List(ctx, opts)
	require.NoError(t, err)
	require.EqualValues(t, 3, result.Total)
	require.Len(t, result.Items, 2)
	require.Equal(t, created[0], result.Items[0])
	require.Equal(t, created[1], result.Items[1])

	// 第二页。
	opts.Page = 2

	result, err = service.List(ctx, opts)
	require.NoError(t, err)
	require.EqualValues(t, 3, result.Total)
	require.Len(t, result.Items, 1)
	require.Equal(t, created[2], result.Items[0])

	// 超过最后一页，total 保持不变。
	opts.Page = 3

	result, err = service.List(ctx, opts)
	require.NoError(t, err)
	require.EqualValues(t, 3, result.Total)
	require.Empty(t, result.Items)

	// 显式最高价格为 0。
	zero := int64(0)
	opts.Page = 1
	opts.MaxPrice = &zero

	result, err = service.List(ctx, opts)
	require.NoError(t, err)
	require.EqualValues(t, 1, result.Total)
	require.Len(t, result.Items, 1)
	require.Equal(t, created[0], result.Items[0])

	// LIKE 通配符按字面字符搜索。
	opts.MaxPrice = nil
	opts.Keyword = prefix + "%"

	result, err = service.List(ctx, opts)
	require.NoError(t, err)
	require.EqualValues(t, 1, result.Total)
	require.Len(t, result.Items, 1)
	require.Equal(t, created[1], result.Items[0])

	// 非法分页参数。
	opts.PageSize = 101

	_, err = service.List(ctx, opts)
	require.ErrorIs(t, err, product.ErrInvalidInput)
}
