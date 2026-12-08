package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"testing"
)

var products = map[int]Product{
	1: {
		ID:    1,
		Name:  "Keyboard",
		Price: 29900,
		Stock: 10,
	},
	2: {
		ID:    2,
		Name:  "Mouse",
		Price: 9900,
		Stock: 20,
	},
}

func fakefindProduct(ctx context.Context, id int) (Product, error) {
	product, ok := products[id]
	if !ok {
		return Product{}, sql.ErrNoRows
	}
	return product, nil
}

func TestGetProduct(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{
			name:       "success",
			path:       "/products/1",
			wantStatus: http.StatusOK,
		},
		{
			name:       "not found",
			path:       "/products/100",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "invalid id",
			path:       "/products/abc",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "negative id",
			path:       "/products/-1",
			wantStatus: http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newRouter(fakefindProduct)
			req := httptest.NewRequest(
				http.MethodGet,
				tt.path,
				nil,
			)
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)
			if recorder.Code != tt.wantStatus {
				t.Errorf(
					"expected status %d, got %d",
					tt.wantStatus,
					recorder.Code,
				)
			}
			resp := recorder.Result()
			defer resp.Body.Close()
			contentType := resp.Header.Get("Content-Type")
			mediaType, _, err := mime.ParseMediaType(contentType)
			if err != nil {
				t.Fatalf("failed to parse Content-Type: %v", err)
			}
			if mediaType != "application/json" {
				t.Fatalf("expected Content-Type application/json, got %s", resp.Header.Get("Content-Type"))
			}

			var product Product
			if tt.wantStatus == http.StatusOK {
				if err := json.Unmarshal(recorder.Body.Bytes(), &product); err != nil {
					t.Fatalf("failed to unmarshal response: %v", err)
				}
				expectedProduct, ok := products[product.ID]
				if !ok {
					t.Fatalf("unexpected product ID: %d", product.ID)
				}
				if product != expectedProduct {
					t.Fatalf("unexpected product data: %+v", product)
				}
			}
		})
	}
}
