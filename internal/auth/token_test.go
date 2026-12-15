package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

func TestVerifyClaims(t *testing.T) {
	secret := []byte(strings.Repeat("a", 32))

	manager, err := NewTokenManager(secret, 30*time.Minute)
	require.NoError(t, err)

	now := time.Now()

	tests := []struct {
		name   string
		method jwt.SigningMethod
		change func(*jwt.RegisteredClaims)
	}{
		{
			name:   "wrong algorithm",
			method: jwt.SigningMethodHS384,
		},
		{
			name: "missing expiration",
			change: func(c *jwt.RegisteredClaims) {
				c.ExpiresAt = nil
			},
		},
		{
			name: "wrong issuer",
			change: func(c *jwt.RegisteredClaims) {
				c.Issuer = "other-service"
			},
		},
		{
			name: "wrong audience",
			change: func(c *jwt.RegisteredClaims) {
				c.Audience = jwt.ClaimStrings{"other-api"}
			},
		},
		{
			name: "invalid subject",
			change: func(c *jwt.RegisteredClaims) {
				c.Subject = "abc"
			},
		},
		{
			name: "zero user ID",
			change: func(c *jwt.RegisteredClaims) {
				c.Subject = "0"
			},
		},
		{
			name: "future issued at",
			change: func(c *jwt.RegisteredClaims) {
				c.IssuedAt = jwt.NewNumericDate(now.Add(time.Hour))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := jwt.RegisteredClaims{
				Subject:   "1",
				Issuer:    issuer,
				Audience:  jwt.ClaimStrings{audience},
				IssuedAt:  jwt.NewNumericDate(now),
				ExpiresAt: jwt.NewNumericDate(now.Add(2 * time.Hour)),
			}

			if tt.change != nil {
				tt.change(&claims)
			}

			method := tt.method
			if method == nil {
				method = jwt.SigningMethodHS256
			}

			raw, err := jwt.NewWithClaims(method, claims).
				SignedString(secret)
			require.NoError(t, err)

			id, err := manager.Verify(raw)

			require.ErrorIs(t, err, ErrInvalidToken)
			require.Zero(t, id)
		})
	}
}
