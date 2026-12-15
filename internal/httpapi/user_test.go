package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestCredentialsPasswordLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 故意不注入 Service：
	// 非法请求必须在调用 Service 之前被拒绝。
	h := NewUserHandler(nil)

	router := gin.New()
	router.POST("/validate", h.Validate)
	router.POST("/register", h.Register)
	router.POST("/login", h.Login)

	send := func(path, password string) *httptest.ResponseRecorder {
		body, err := json.Marshal(CredentialsRequest{
			Username: "john",
			Password: password,
		})
		require.NoError(t, err)

		req := httptest.NewRequest(
			http.MethodPost, path, bytes.NewReader(body),
		)
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	password72 := strings.Repeat("密", 24)
	password73 := password72 + "a"

	t.Run("72 bytes accepted", func(t *testing.T) {
		w := send("/validate", password72)

		require.Equal(t, http.StatusOK, w.Code)
		require.JSONEq(t, `{"status":"validated"}`, w.Body.String())
	})

	for _, path := range []string{
		"/validate", "/register", "/login",
	} {
		t.Run(path+"/73 bytes rejected", func(t *testing.T) {
			w := send(path, password73)

			require.Equal(t, http.StatusBadRequest, w.Code)
			require.JSONEq(t, `{"error":"Invalid request"}`, w.Body.String())
		})
	}
}
