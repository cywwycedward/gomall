package main

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUserValidate(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "success",
			body:       `{"username": "john", "password": "password123"}`,
			wantStatus: http.StatusOK,
		},
		{
			name:       "username equals 3",
			body:       `{"username": "amy", "password": "password123"}`,
			wantStatus: http.StatusOK,
		},
		{
			name:       "password equals 8",
			body:       `{"username": "jane", "password": "password"}`,
			wantStatus: http.StatusOK,
		},
		{
			name:       "username too short",
			body:       `{"username": "ja", "password": "password456"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "username too long",
			body:       `{"username": "jojojojojojojojojojojojojojojojojojojojojojojo", "password": "password123"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "illegal characters in username",
			body:       `{"username": "!@#@$%", "password": "password123"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "password too short",
			body:       `{"username": "jojo", "password": "passwor"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "password too long",
			body: `{"username": "jojo", "password":` +
				strings.Repeat(`"a"`, 65) + `}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "lack of username",
			body:       `{"password": "password123"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "lack of password",
			body:       `{"username": "jojo"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong type of parameters",
			body:       `{"username": 123, "password": true}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong format",
			body:       `{"username": "jojo", "password": "password123"`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty body",
			body:       ``,
			wantStatus: http.StatusBadRequest,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newRouter(fakefindProduct)
			req := httptest.NewRequest(
				http.MethodPost,
				"/users/validate",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")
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
				t.Errorf("failed to parse Content-Type: %v", err)
			}
			if mediaType != "application/json" {
				t.Errorf("expected Content-Type application/json, got %s", resp.Header.Get("Content-Type"))
			}
			var body map[string]string
			if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
				t.Errorf("failed to unmarshal response body: %v", err)
			}
			if tt.wantStatus == http.StatusOK {
				if len(body) != 1 || body["status"] != "validated" {
					t.Error("unexpected success response")
				}
			} else {
				if len(body) != 1 || body["error"] != "Invalid request" {
					t.Error("unexpected error response")
				}
			}

		})
	}
}
