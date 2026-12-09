package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	router := newRouter(
		unexpectedProductFinder(t),
		unexpectedUserCreator(t),
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/health",
		nil,
	)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	assertJSON(
		t,
		recorder,
		http.StatusOK,
		map[string]string{
			"status": "running",
		},
	)
}

func TestGetProduct(t *testing.T) {
	keyboard := Product{
		ID:    1,
		Name:  "Keyboard",
		Price: 29900,
		Stock: 10,
	}

	mouse := Product{
		ID:    2,
		Name:  "Mouse",
		Price: 9900,
		Stock: 20,
	}

	tests := []struct {
		name        string
		path        string
		findProduct Product
		findErr     error
		wantID      int
		wantCalls   int
		wantStatus  int
		wantBody    any
	}{
		{
			name:        "get keyboard",
			path:        "/products/1",
			findProduct: keyboard,
			wantID:      1,
			wantCalls:   1,
			wantStatus:  http.StatusOK,
			wantBody:    keyboard,
		},
		{
			name:        "get mouse",
			path:        "/products/2",
			findProduct: mouse,
			wantID:      2,
			wantCalls:   1,
			wantStatus:  http.StatusOK,
			wantBody:    mouse,
		},
		{
			name:       "product not found",
			path:       "/products/100",
			findErr:    sql.ErrNoRows,
			wantID:     100,
			wantCalls:  1,
			wantStatus: http.StatusNotFound,
			wantBody: map[string]string{
				"error": "Product not found",
			},
		},
		{
			name:       "wrapped not found error",
			path:       "/products/100",
			findErr:    fmt.Errorf("find product: %w", sql.ErrNoRows),
			wantID:     100,
			wantCalls:  1,
			wantStatus: http.StatusNotFound,
			wantBody: map[string]string{
				"error": "Product not found",
			},
		},
		{
			name:       "non integer ID",
			path:       "/products/abc",
			wantStatus: http.StatusBadRequest,
			wantBody: map[string]string{
				"error": "Invalid product ID",
			},
		},
		{
			name:       "zero ID",
			path:       "/products/0",
			wantStatus: http.StatusBadRequest,
			wantBody: map[string]string{
				"error": "Invalid product ID",
			},
		},
		{
			name:       "negative ID",
			path:       "/products/-1",
			wantStatus: http.StatusBadRequest,
			wantBody: map[string]string{
				"error": "Invalid product ID",
			},
		},
		{
			name:       "decimal ID",
			path:       "/products/1.5",
			wantStatus: http.StatusBadRequest,
			wantBody: map[string]string{
				"error": "Invalid product ID",
			},
		},
		{
			name:       "integer overflow",
			path:       "/products/999999999999999999999999",
			wantStatus: http.StatusBadRequest,
			wantBody: map[string]string{
				"error": "Invalid product ID",
			},
		},
		{
			name:       "database failure",
			path:       "/products/1",
			findErr:    errors.New("database unavailable"),
			wantID:     1,
			wantCalls:  1,
			wantStatus: http.StatusInternalServerError,
			wantBody: map[string]string{
				"error": "Internal server error",
			},
		},
		{
			name:       "database timeout",
			path:       "/products/1",
			findErr:    context.DeadlineExceeded,
			wantID:     1,
			wantCalls:  1,
			wantStatus: http.StatusInternalServerError,
			wantBody: map[string]string{
				"error": "Internal server error",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			var capturedCtx context.Context

			fakeFindProduct := func(
				ctx context.Context,
				id int,
			) (Product, error) {
				calls++
				capturedCtx = ctx

				if tt.wantCalls == 0 {
					t.Error("findProduct must not be called")
					return Product{}, errors.New("unexpected query")
				}

				assertDBContext(t, ctx)

				if id != tt.wantID {
					t.Errorf(
						"want query ID %d, got %d",
						tt.wantID,
						id,
					)
				}

				return tt.findProduct, tt.findErr
			}

			router := newRouter(
				fakeFindProduct,
				unexpectedUserCreator(t),
			)

			req := withTestContext(
				httptest.NewRequest(
					http.MethodGet,
					tt.path,
					nil,
				),
			)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			if calls != tt.wantCalls {
				t.Errorf(
					"want %d query calls, got %d",
					tt.wantCalls,
					calls,
				)
			}

			if tt.wantCalls > 0 {
				assertContextCanceled(t, capturedCtx)
			}

			assertJSON(
				t,
				recorder,
				tt.wantStatus,
				tt.wantBody,
			)
		})
	}
}

// 使用真实 MySQL 验证商品持久化查询。
func TestFindProductByIDIntegration(t *testing.T) {
	sqlDB, db := setupTestDB(t)

	product := Product{
		Name:  "IntegrationTestProduct",
		Price: 12900,
		Stock: 20,
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	// 1. 插入独立测试数据。
	result, err := sqlDB.ExecContext(
		ctx,
		`INSERT INTO products (name, price, stock)
		 VALUES (?, ?, ?)`,
		product.Name,
		product.Price,
		product.Stock,
	)
	if err != nil {
		t.Fatalf("insert test product: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("get product ID: %v", err)
	}

	// 注册清理函数，确保测试结束后删除测试商品。
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_, err := sqlDB.ExecContext(
			ctx,
			"DELETE FROM products WHERE id = ?",
			id,
		)
		if err != nil {
			t.Errorf("delete test product: %v", err)
		}
	})

	if id <= 0 || int64(int(id)) != id {
		t.Fatal("invalid product ID")
	}

	product.ID = int(id)

	// 2. 构建真实 Router。
	router := newIntegrationRouter(sqlDB, db)

	getProduct := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(
			http.MethodGet,
			fmt.Sprintf("/products/%d", product.ID),
			nil,
		)

		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		return recorder
	}

	// 3. 查询真实数据库中的商品。
	assertJSON(
		t,
		getProduct(),
		http.StatusOK,
		product,
	)

	// 4. 修改数据库库存。
	product.Stock = 99

	_, err = sqlDB.ExecContext(
		ctx,
		"UPDATE products SET stock = ? WHERE id = ?",
		product.Stock,
		product.ID,
	)
	if err != nil {
		t.Fatalf("update test product: %v", err)
	}

	// 5. 不重启服务，再次请求应该获得最新库存。
	assertJSON(
		t,
		getProduct(),
		http.StatusOK,
		product,
	)

	// 6. 删除商品，验证真实 sql.ErrNoRows 的转换。
	_, err = sqlDB.ExecContext(
		ctx,
		"DELETE FROM products WHERE id = ?",
		product.ID,
	)
	if err != nil {
		t.Fatalf("delete test product: %v", err)
	}

	assertJSON(
		t,
		getProduct(),
		http.StatusNotFound,
		map[string]string{
			"error": "Product not found",
		},
	)
}
