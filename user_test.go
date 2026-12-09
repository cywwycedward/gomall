package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// 检查 HTTP 状态码、Content-Type 和完整 JSON 内容。
func assertJSON(
	t *testing.T,
	recorder *httptest.ResponseRecorder,
	wantStatus int,
	wantBody any,
) {
	t.Helper()

	resp := recorder.Result()
	defer resp.Body.Close()

	if resp.StatusCode != wantStatus {
		t.Fatalf(
			"want status %d, got %d",
			wantStatus,
			resp.StatusCode,
		)
	}

	mediaType, _, err := mime.ParseMediaType(
		resp.Header.Get("Content-Type"),
	)
	if err != nil || mediaType != "application/json" {
		t.Errorf(
			"unexpected Content-Type: %q",
			resp.Header.Get("Content-Type"),
		)
	}

	got := decodeTestJSON(t, recorder.Body.String())

	expected, err := json.Marshal(wantBody)
	if err != nil {
		t.Fatalf("marshal expected response: %v", err)
	}

	want := decodeTestJSON(t, string(expected))

	if !reflect.DeepEqual(got, want) {
		t.Errorf("unexpected JSON response; want %s", expected)
	}
}

// UseNumber 避免将所有 JSON 数字默认转换为 float64。
func decodeTestJSON(t *testing.T, body string) any {
	t.Helper()

	if !json.Valid([]byte(body)) {
		t.Fatal("response is not valid JSON")
	}

	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.UseNumber()

	var result any

	if err := decoder.Decode(&result); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}

	return result
}

// 生成注册请求的 JSON Body。
func registerBody(
	t *testing.T,
	username, password string,
) string {
	t.Helper()

	body, err := json.Marshal(RegisterRequest{
		Username: username,
		Password: password,
	})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	return string(body)
}

// 构建 JSON POST 请求。
func newJSONRequest(path, body string) *http.Request {
	req := httptest.NewRequest(
		http.MethodPost,
		path,
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")
	return req
}

// 本次测试不应调用商品查询。
func unexpectedProductFinder(t *testing.T) productFinder {
	t.Helper()

	return func(ctx context.Context, id int) (Product, error) {
		t.Error("unexpected productFinder call")
		return Product{}, errors.New("unexpected product query")
	}
}

// 本次测试不应调用用户创建。
func unexpectedUserCreator(t *testing.T) userCreator {
	t.Helper()

	return func(ctx context.Context, user *User) error {
		t.Error("unexpected userCreator call")
		return errors.New("unexpected user creation")
	}
}

// 用于验证 Context 是否从 HTTP 请求向下传递。
type testContextKey struct{}

func withTestContext(req *http.Request) *http.Request {
	ctx := context.WithValue(
		req.Context(),
		testContextKey{},
		true,
	)
	return req.WithContext(ctx)
}

func assertDBContext(t *testing.T, ctx context.Context) {
	t.Helper()

	if ctx.Value(testContextKey{}) != true {
		t.Error("database context did not inherit request context")
	}

	deadline, ok := ctx.Deadline()
	if !ok {
		t.Error("database context has no deadline")
	} else if time.Until(deadline) > 2*time.Second {
		t.Error("database context deadline exceeds 2 seconds")
	}

	if err := ctx.Err(); err != nil {
		t.Errorf("database context already canceled: %v", err)
	}
}

func assertContextCanceled(t *testing.T, ctx context.Context) {
	t.Helper()

	if ctx == nil {
		t.Error("database context was not captured")
		return
	}

	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Error("database context was not canceled after handler returned")
	}
}

func TestUserValidate(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "success",
			body:       registerBody(t, "john", "password123"),
			wantStatus: http.StatusOK,
		},
		{
			name:       "username length 3",
			body:       registerBody(t, "abc", "password123"),
			wantStatus: http.StatusOK,
		},
		{
			name:       "username length 32",
			body:       registerBody(t, strings.Repeat("a", 32), "password123"),
			wantStatus: http.StatusOK,
		},
		{
			name:       "username length 2",
			body:       registerBody(t, "ab", "password123"),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "username length 33",
			body:       registerBody(t, strings.Repeat("a", 33), "password123"),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "illegal username characters",
			body:       registerBody(t, "john@123", "password123"),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "non ASCII username",
			body:       registerBody(t, "中文用户", "password123"),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "password length 8",
			body:       registerBody(t, "john", strings.Repeat("a", 8)),
			wantStatus: http.StatusOK,
		},
		{
			name:       "password length 64",
			body:       registerBody(t, "john", strings.Repeat("a", 64)),
			wantStatus: http.StatusOK,
		},
		{
			name:       "password length 7",
			body:       registerBody(t, "john", strings.Repeat("a", 7)),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "password length 65",
			body:       registerBody(t, "john", strings.Repeat("a", 65)),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing username",
			body:       `{"password":"password123"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing password",
			body:       `{"username":"john"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty username",
			body:       registerBody(t, "", "password123"),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty password",
			body:       registerBody(t, "john", ""),
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong field types",
			body:       `{"username":123,"password":true}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid JSON",
			body:       `{"username":"john","password":"password123"`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty body",
			body:       "",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := newRouter(
				unexpectedProductFinder(t),
				unexpectedUserCreator(t),
			)

			req := newJSONRequest(
				"/users/validate",
				tt.body,
			)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			wantBody := map[string]string{
				"status": "validated",
			}

			if tt.wantStatus == http.StatusBadRequest {
				wantBody = map[string]string{
					"error": "Invalid request",
				}
			}

			assertJSON(
				t,
				recorder,
				tt.wantStatus,
				wantBody,
			)
		})
	}
}

func TestRegister(t *testing.T) {
	const username = "john"
	const password = "password123"

	validBody := registerBody(t, username, password)

	// 24 个汉字 * 3 字节 = 72 字节。
	password72 := strings.Repeat("中", 24)

	// 72 + 1 = 73 字节。
	password73 := password72 + "a"

	tests := []struct {
		name         string
		body         string
		createErr    error
		wantCalls    int
		wantPassword string
		wantStatus   int
		wantError    string
	}{
		{
			name:         "success",
			body:         validBody,
			wantCalls:    1,
			wantPassword: password,
			wantStatus:   http.StatusCreated,
		},
		{
			name:       "invalid username",
			body:       registerBody(t, "a", password),
			wantStatus: http.StatusBadRequest,
			wantError:  "Invalid request",
		},
		{
			name:       "invalid password",
			body:       registerBody(t, username, "123"),
			wantStatus: http.StatusBadRequest,
			wantError:  "Invalid request",
		},
		{
			name:       "invalid JSON",
			body:       `{"username":"john"`,
			wantStatus: http.StatusBadRequest,
			wantError:  "Invalid request",
		},
		{
			name:       "empty body",
			body:       "",
			wantStatus: http.StatusBadRequest,
			wantError:  "Invalid request",
		},
		{
			name:         "password exactly 72 bytes",
			body:         registerBody(t, username, password72),
			wantCalls:    1,
			wantPassword: password72,
			wantStatus:   http.StatusCreated,
		},
		{
			name:       "password exceeds 72 bytes",
			body:       registerBody(t, username, password73),
			wantStatus: http.StatusBadRequest,
			wantError:  "Invalid request",
		},
		{
			name:       "password exceeds 64 runes",
			body:       registerBody(t, username, strings.Repeat("a", 65)),
			wantStatus: http.StatusBadRequest,
			wantError:  "Invalid request",
		},
		{
			name:       "request body too large",
			body:       strings.Repeat(" ", 8<<10) + validBody,
			wantStatus: http.StatusBadRequest,
			wantError:  "Invalid request",
		},
		{
			name:         "duplicate username",
			body:         validBody,
			createErr:    ErrUsernameExists,
			wantCalls:    1,
			wantPassword: password,
			wantStatus:   http.StatusConflict,
			wantError:    "Username already exists",
		},
		{
			name:         "wrapped duplicate error",
			body:         validBody,
			createErr:    fmt.Errorf("database: %w", ErrUsernameExists),
			wantCalls:    1,
			wantPassword: password,
			wantStatus:   http.StatusConflict,
			wantError:    "Username already exists",
		},
		{
			name:         "database failure",
			body:         validBody,
			createErr:    errors.New("database unavailable"),
			wantCalls:    1,
			wantPassword: password,
			wantStatus:   http.StatusInternalServerError,
			wantError:    "Internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			var capturedCtx context.Context

			fakeCreate := func(
				ctx context.Context,
				user *User,
			) error {
				calls++
				capturedCtx = ctx

				if tt.wantCalls == 0 {
					t.Error("create must not be called")
					return errors.New("unexpected create call")
				}

				assertDBContext(t, ctx)

				if user == nil {
					t.Error("user must not be nil")
					return errors.New("nil user")
				}

				if user.ID != 0 {
					t.Error("user ID must be generated by database")
				}

				if user.Username != username {
					t.Errorf(
						"want username %q, got %q",
						username,
						user.Username,
					)
				}

				if user.PasswordHash == tt.wantPassword {
					t.Error("password must not be stored in plaintext")
				}

				if !verifyPassword(
					user.PasswordHash,
					tt.wantPassword,
				) {
					t.Error("invalid password hash")
				}

				if tt.createErr != nil {
					return tt.createErr
				}

				// 模拟 GORM 回填数据库自增 ID。
				user.ID = 1

				return nil
			}

			router := newRouter(
				unexpectedProductFinder(t),
				fakeCreate,
			)

			req := withTestContext(
				newJSONRequest("/users/register", tt.body),
			)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			if calls != tt.wantCalls {
				t.Errorf(
					"want %d create calls, got %d",
					tt.wantCalls,
					calls,
				)
			}

			if tt.wantCalls > 0 {
				assertContextCanceled(t, capturedCtx)
			}

			var wantBody any

			if tt.wantStatus == http.StatusCreated {
				wantBody = UserResponse{
					ID:       1,
					Username: username,
				}
			} else {
				wantBody = map[string]string{
					"error": tt.wantError,
				}
			}

			assertJSON(
				t,
				recorder,
				tt.wantStatus,
				wantBody,
			)
		})
	}
}

func TestPassword(t *testing.T) {
	const password = "password123"

	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}

	t.Run("not plaintext", func(t *testing.T) {
		if hash == "" || hash == password {
			t.Error("invalid password hash")
		}
	})

	t.Run("correct password", func(t *testing.T) {
		if !verifyPassword(hash, password) {
			t.Error("correct password rejected")
		}
	})

	t.Run("wrong password", func(t *testing.T) {
		if verifyPassword(hash, "wrongpassword") {
			t.Error("wrong password accepted")
		}
	})

	t.Run("invalid hash", func(t *testing.T) {
		if verifyPassword("invalid-hash", password) {
			t.Error("invalid hash accepted")
		}
	})

	t.Run("random salt", func(t *testing.T) {
		secondHash, err := hashPassword(password)
		if err != nil {
			t.Fatal(err)
		}

		if hash == secondHash {
			t.Error("expected different hashes for the same password")
		}

		if !verifyPassword(secondHash, password) {
			t.Error("second hash failed verification")
		}
	})

	t.Run("72 byte password", func(t *testing.T) {
		password72 := strings.Repeat("a", 72)

		hash72, err := hashPassword(password72)
		if err != nil {
			t.Fatalf("72 byte password rejected: %v", err)
		}

		if !verifyPassword(hash72, password72) {
			t.Error("72 byte password failed verification")
		}

		// 防止超过 72 字节的密码被当成相同密码。
		if verifyPassword(hash72, password72+"x") {
			t.Error("overlong password incorrectly accepted")
		}
	})

	t.Run("73 byte password", func(t *testing.T) {
		_, err := hashPassword(strings.Repeat("a", 73))

		if !errors.Is(err, bcrypt.ErrPasswordTooLong) {
			t.Error("expected bcrypt.ErrPasswordTooLong")
		}
	})
}

func setupTestDB(t *testing.T) (*sql.DB, *gorm.DB) {
	t.Helper()

	if err := godotenv.Load(); err != nil &&
		!errors.Is(err, os.ErrNotExist) {
		t.Fatalf("load .env file: %v", err)
	}

	dsn := os.Getenv("GOMALL_TEST_DSN")
	if dsn == "" {
		t.Skip("GOMALL_TEST_DSN is not configured")
	}

	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal("invalid test database DSN")
	}

	if cfg.DBName != "gomall_test" {
		t.Fatal("integration tests must use gomall_test")
	}

	sqlDB, err := openDB(dsn)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})

	db, err := openORM(sqlDB)
	if err != nil {
		t.Fatalf("open test ORM: %v", err)
	}

	return sqlDB, db
}

// 生成独立测试用户名，并注册数据清理操作。
func newTestUsername(t *testing.T, db *sql.DB) string {
	t.Helper()

	var randomBytes [8]byte

	if _, err := rand.Read(randomBytes[:]); err != nil {
		t.Fatal(err)
	}

	username := fmt.Sprintf("test%x", randomBytes)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_, err := db.ExecContext(
			ctx,
			"DELETE FROM users WHERE username = ?",
			username,
		)
		if err != nil {
			t.Errorf("delete test user: %v", err)
		}
	})

	return username
}

// 构建使用真实 MySQL 的 Router。
func newIntegrationRouter(
	sqlDB *sql.DB,
	db *gorm.DB,
) *gin.Engine {
	return newRouter(
		func(ctx context.Context, id int) (Product, error) {
			return findProductByID(ctx, sqlDB, id)
		},
		func(ctx context.Context, user *User) error {
			return createUser(ctx, db, user)
		},
	)
}

// 执行真实注册业务，但不需要监听 HTTP 端口。
func sendRegister(
	router http.Handler,
	body string,
) *httptest.ResponseRecorder {
	req := newJSONRequest("/users/register", body)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	return recorder
}

// 检查成功注册响应，并取得数据库生成的 ID。
func assertRegisterSuccess(
	t *testing.T,
	recorder *httptest.ResponseRecorder,
	username string,
) UserResponse {
	t.Helper()

	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"want status 201, got %d",
			recorder.Code,
		)
	}

	var response UserResponse

	if err := json.Unmarshal(
		recorder.Body.Bytes(),
		&response,
	); err != nil {
		t.Fatalf("decode register response: %v", err)
	}

	if response.ID <= 0 {
		t.Fatal("invalid generated user ID")
	}

	assertJSON(
		t,
		recorder,
		http.StatusCreated,
		UserResponse{
			ID:       response.ID,
			Username: username,
		},
	)

	return response
}

// 使用原生 SQL 验证真实持久化结果。
func assertStoredUser(
	t *testing.T,
	db *sql.DB,
	username, password string,
	wantID int64,
) {
	t.Helper()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	var user User

	err := db.QueryRowContext(
		ctx,
		`SELECT id, username, password_hash
		 FROM users
		 WHERE username = ?`,
		username,
	).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
	)
	if err != nil {
		t.Fatalf("query stored user: %v", err)
	}

	if user.ID != wantID {
		t.Errorf(
			"want user ID %d, got %d",
			wantID,
			user.ID,
		)
	}

	if user.Username != username {
		t.Error("stored username does not match")
	}

	if user.PasswordHash == password {
		t.Error("password stored in plaintext")
	}

	if !verifyPassword(user.PasswordHash, password) {
		t.Error("stored password hash is invalid")
	}

	var count int

	err = db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM users WHERE username = ?",
		username,
	).Scan(&count)
	if err != nil {
		t.Fatalf("count users: %v", err)
	}

	if count != 1 {
		t.Errorf("want exactly 1 user, got %d", count)
	}
}

func TestRegisterIntegration(t *testing.T) {
	sqlDB, db := setupTestDB(t)

	router := newIntegrationRouter(sqlDB, db)

	username := newTestUsername(t, sqlDB)
	password := "password123"

	body := registerBody(t, username, password)

	// 1. 首次注册应该成功。
	recorder := sendRegister(router, body)

	response := assertRegisterSuccess(
		t,
		recorder,
		username,
	)

	// 2. 同名用户重复注册应该失败。
	assertJSON(
		t,
		sendRegister(router, body),
		http.StatusConflict,
		map[string]string{
			"error": "Username already exists",
		},
	)

	// 3. 大小写不同的用户名仍应触发唯一约束。
	upperBody := registerBody(
		t,
		strings.ToUpper(username),
		password,
	)

	assertJSON(
		t,
		sendRegister(router, upperBody),
		http.StatusConflict,
		map[string]string{
			"error": "Username already exists",
		},
	)

	// 4. 检查持久化数据、密码哈希及最终记录数。
	assertStoredUser(
		t,
		sqlDB,
		username,
		password,
		response.ID,
	)
}

func TestConcurrentRegisterIntegration(t *testing.T) {
	sqlDB, db := setupTestDB(t)

	router := newIntegrationRouter(sqlDB, db)

	username := newTestUsername(t, sqlDB)
	password := "password123"

	body := registerBody(t, username, password)

	const requestCount = 5

	start := make(chan struct{})

	results := make(
		chan *httptest.ResponseRecorder,
		requestCount,
	)

	// 创建 5 个并发注册任务。
	for i := 0; i < requestCount; i++ {
		go func() {
			// 等待统一开始信号。
			<-start

			recorder := sendRegister(router, body)

			results <- recorder
		}()
	}

	// 释放所有等待中的 Goroutine。
	close(start)

	// 先收集全部请求结果，确保业务操作全部完成。
	recorders := make(
		[]*httptest.ResponseRecorder,
		0,
		requestCount,
	)

	for i := 0; i < requestCount; i++ {
		recorders = append(recorders, <-results)
	}

	successCount := 0
	conflictCount := 0
	var createdID int64

	for _, recorder := range recorders {
		switch recorder.Code {
		case http.StatusCreated:
			successCount++

			response := assertRegisterSuccess(
				t,
				recorder,
				username,
			)
			createdID = response.ID

		case http.StatusConflict:
			conflictCount++

			assertJSON(
				t,
				recorder,
				http.StatusConflict,
				map[string]string{
					"error": "Username already exists",
				},
			)

		default:
			t.Errorf(
				"unexpected status: %d",
				recorder.Code,
			)
		}
	}

	if successCount != 1 {
		t.Errorf(
			"want 1 successful request, got %d",
			successCount,
		)
	}

	if conflictCount != requestCount-1 {
		t.Errorf(
			"want %d conflicting requests, got %d",
			requestCount-1,
			conflictCount,
		)
	}

	if createdID == 0 {
		t.Fatal("no user was created")
	}

	assertStoredUser(
		t,
		sqlDB,
		username,
		password,
		createdID,
	)

	t.Logf(
		"concurrent registration: success=%d, conflict=%d",
		successCount,
		conflictCount,
	)
}
