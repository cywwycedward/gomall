package httpapi

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"

	"gomall/internal/auth"
)

func TestRequireAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 仅用于测试的固定密钥。
	secret := []byte(strings.Repeat("a", 32))

	tokens, err := auth.NewTokenManager(
		secret,
		30*time.Minute,
	)
	require.NoError(t, err)

	valid, err := tokens.Issue(1)
	require.NoError(t, err)

	parts := strings.Split(valid, ".")
	require.Len(t, parts, 3)

	payload, err := base64.RawURLEncoding.
		DecodeString(parts[1])
	require.NoError(t, err)

	changed := strings.Replace(
		string(payload),
		`"sub":"1"`,
		`"sub":"2"`,
		1,
	)
	require.NotEqual(t, string(payload), changed)

	parts[1] = base64.RawURLEncoding.
		EncodeToString([]byte(changed))
	tampered := strings.Join(parts, ".")

	expired, err := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.RegisteredClaims{
			Subject: "1",
			Issuer:  "gomall",
			Audience: jwt.ClaimStrings{
				"gomall-api",
			},
			ExpiresAt: jwt.NewNumericDate(
				time.Now().Add(-time.Hour),
			),
		},
	).SignedString(secret)
	require.NoError(t, err)

	tests := []struct {
		name       string
		header     string
		wantStatus int
		wantBody   string
	}{
		{
			"valid token",
			"Bearer " + valid,
			http.StatusOK,
			`{"id":1}`,
		},
		{
			"missing token",
			"",
			http.StatusUnauthorized,
			`{"error":"Unauthorized"}`,
		},
		{
			"invalid token",
			"Bearer invalid",
			http.StatusUnauthorized,
			`{"error":"Unauthorized"}`,
		},
		{
			"tampered token",
			"Bearer " + tampered,
			http.StatusUnauthorized,
			`{"error":"Unauthorized"}`,
		},
		{
			"expired token",
			"Bearer " + expired,
			http.StatusUnauthorized,
			`{"error":"Unauthorized"}`,
		},
		{
			"wrong scheme",
			"Basic " + valid,
			http.StatusUnauthorized,
			`{"error":"Unauthorized"}`,
		},
	}

	router := gin.New()
	calls := 0
	router.GET("/protected", RequireAuth(tokens),
		func(c *gin.Context) {
			calls++
			id, ok := currentUserID(c)
			if !ok {
				c.Status(http.StatusInternalServerError)
				return
			}
			c.JSON(http.StatusOK, gin.H{"id": id})
		},
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls = 0
			req := httptest.NewRequest(
				http.MethodGet,
				"/protected",
				nil,
			)

			req.Header.Set("Authorization", tt.header)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			require.Equal(
				t, tt.wantStatus, recorder.Code,
			)
			require.Contains(
				t,
				recorder.Result().Header.Get("Content-Type"),
				"application/json",
			)
			require.JSONEq(
				t, tt.wantBody, recorder.Body.String(),
			)
			if tt.wantStatus == http.StatusOK {
				require.Equal(t, 1, calls)
			} else {
				require.Zero(t, calls)

				require.Equal(
					t,
					"Bearer",
					recorder.Result().Header.Get("WWW-Authenticate"),
				)
			}

		})
	}
}
