package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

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
			router := newRouter()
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
		})
	}
}

func TestProductResponse(t *testing.T) {
	router := newRouter()
	req := httptest.NewRequest(
		http.MethodGet,
		"/products/1",
		nil,
	)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Errorf(
			"expected status %d, got %d",
			http.StatusOK,
			recorder.Code,
		)
		return
	}
	var product Product // 等价于：var product Product=Product{} 和 product:=Product{}
	if err := json.Unmarshal(recorder.Body.Bytes(), &product); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if product.ID != 1 || product.Name != "Keyboard" || product.Price != 29900 || product.Stock != 10 {
		t.Errorf("unexpected product data: %+v", product)
	}
}
