package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"gomall/internal/auth"
	"gomall/internal/httpapi"
	"gomall/internal/mysqlstore"
	"gomall/internal/product"
	"gomall/internal/user"
)

func openIntegrationDB(t *testing.T) (*sql.DB, *gorm.DB) {
	t.Helper()

	if err := godotenv.Load(); err != nil &&
		!errors.Is(err, os.ErrNotExist) {
		t.Fatal("failed to load .env")
	}

	dsn := os.Getenv("GOMALL_TEST_DSN")
	require.NotEmpty(t, dsn, "test DSN is required")

	cfg, err := mysql.ParseDSN(dsn)
	require.True(t, err == nil, "invalid test DSN")
	require.Equal(t, "gomall_test", cfg.DBName)

	sqlDB, err := openDB(dsn)
	require.True(t, err == nil, "cannot connect to test database")

	t.Cleanup(func() {
		require.NoError(t, sqlDB.Close())
	})

	db, err := openORM(sqlDB)
	require.NoError(t, err)

	return sqlDB, db
}

func TestAuthIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	sqlDB, db := openIntegrationDB(t)

	tokens, err := auth.NewTokenManager(
		[]byte(strings.Repeat("a", 32)),
		30*time.Minute,
	)
	require.NoError(t, err)

	repo := mysqlstore.NewUserRepository(db)
	service := user.NewService(repo, tokens)
	users := httpapi.NewUserHandler(service)

	productRepo := mysqlstore.NewProductRepository(db)
	productService := product.NewService(productRepo)
	productHandler := httpapi.NewProductHandler(productService)

	var adminID int64

	if raw := os.Getenv("GOMALL_PRODUCT_ADMIN_ID"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		require.NoError(t, err)
		adminID = id
	}
	router := newRouter(
		productHandler,
		users,
		tokens,
		httpapi.RequireProductAdmin(adminID, service),
	)

	var random [8]byte
	_, err = rand.Read(random[:])
	require.NoError(t, err)

	username := "test" + hex.EncodeToString(random[:])
	password := "password123"

	t.Cleanup(func() {
		_, err := sqlDB.Exec(
			"DELETE FROM users WHERE username = ?",
			username,
		)
		require.NoError(t, err)
	})

	send := func(
		method, path string,
		payload any,
		token string,
	) *httptest.ResponseRecorder {
		var body []byte

		if payload != nil {
			body, err = json.Marshal(payload)
			require.NoError(t, err)
		}

		req := httptest.NewRequest(
			method, path, bytes.NewReader(body),
		)

		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	credentials := httpapi.CredentialsRequest{
		Username: username,
		Password: password,
	}

	// 1. 注册成功。
	w := send(http.MethodPost, "/users/register", credentials, "")
	require.Equal(t, http.StatusCreated, w.Code)

	var registered httpapi.UserResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &registered))
	require.Positive(t, registered.ID)
	require.Equal(t, username, registered.Username)
	require.NotContains(t, w.Body.String(), "password")

	// 2. 确认真实存储的密码是 bcrypt 哈希。
	var storedHash string
	err = sqlDB.QueryRow(
		"SELECT password_hash FROM users WHERE id = ?",
		registered.ID,
	).Scan(&storedHash)

	require.NoError(t, err)
	require.NotEqual(t, password, storedHash)
	require.NoError(t, bcrypt.CompareHashAndPassword(
		[]byte(storedHash), []byte(password),
	))

	// 3. 重复注册。
	w = send(http.MethodPost, "/users/register", credentials, "")
	require.Equal(t, http.StatusConflict, w.Code)
	require.JSONEq(t,
		`{"error":"Username already exists"}`,
		w.Body.String(),
	)

	// 4. 正确登录。
	w = send(http.MethodPost, "/users/login", credentials, "")
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "no-store", w.Result().Header.Get("Cache-Control"))

	var login httpapi.LoginResponse
	require.True(t, json.Unmarshal(w.Body.Bytes(), &login) == nil)
	require.True(t, login.AccessToken != "")
	require.Equal(t, "Bearer", login.TokenType)

	// 5. 错误密码与不存在的用户名。
	for _, invalid := range []httpapi.CredentialsRequest{
		{Username: username, Password: "wrongpassword"},
		{Username: username + "x", Password: password},
	} {
		w = send(http.MethodPost, "/users/login", invalid, "")
		require.Equal(t, http.StatusUnauthorized, w.Code)
		require.JSONEq(t,
			`{"error":"Invalid credentials"}`,
			w.Body.String(),
		)
	}

	// 6. 使用有效 Token 查询当前用户。
	w = send(http.MethodGet, "/users/me", nil, login.AccessToken)
	require.Equal(t, http.StatusOK, w.Code)

	var current httpapi.UserResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &current))
	require.Equal(t, registered, current)

	// 7. 未携带 Token。
	w = send(http.MethodGet, "/users/me", nil, "")
	require.Equal(t, http.StatusUnauthorized, w.Code)

	// 8. 删除用户，验证旧 Token 与业务状态的区别。
	_, err = sqlDB.Exec(
		"DELETE FROM users WHERE id = ?",
		registered.ID,
	)
	require.NoError(t, err)

	id, err := tokens.Verify(login.AccessToken)
	require.NoError(t, err)
	require.Equal(t, registered.ID, id)

	w = send(http.MethodGet, "/users/me", nil, login.AccessToken)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	require.Equal(t, "Bearer", w.Result().Header.Get("WWW-Authenticate"))
}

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
