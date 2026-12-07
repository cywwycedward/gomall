package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetProduct(t *testing.T) {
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
	}
}

func TestProductNotFound(t *testing.T) {
	router := newRouter()
	req := httptest.NewRequest(
		http.MethodGet,
		"/products/100",
		nil,
	)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusNotFound {
		t.Errorf(
			"expected status %d, got %d",
			http.StatusNotFound,
			recorder.Code,
		)
	}
}

func TestInvalidProductID(t *testing.T) {
	router := newRouter()
	req := httptest.NewRequest(
		http.MethodGet,
		"/products/abc",
		nil,
	)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestNegativeProductID(t *testing.T) {
	router := newRouter()
	req := httptest.NewRequest(
		http.MethodGet,
		"/products/-1",
		nil,
	)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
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
		t.Errorf("failed to unmarshal response: %v", err)
	}
	if product.ID != 1 || product.Name != "Keyboard" || product.Price != 29900 || product.Stock != 10 {
		t.Errorf("unexpected product data: %+v", product)
	}
}
