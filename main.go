package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"gomall/internal/auth"
	"gomall/internal/httpapi"
	"gomall/internal/mysqlstore"
	"gomall/internal/order"
	"gomall/internal/product"
	"gomall/internal/user"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to load .env file: %w", err)
	}
	dsn := os.Getenv("GOMALL_DSN")
	if dsn == "" {
		return errors.New("GOMALL_DSN environment variable is not set")
	}
	sqlDB, err := openDB(dsn)
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	db, err := openORM(sqlDB)
	if err != nil {
		return fmt.Errorf("open ORM: %w", err)
	}
	secret, err := hex.DecodeString(
		os.Getenv("GOMALL_JWT_SECRET"),
	)
	if err != nil {
		return errors.New("invalid JWT secret encoding")
	}
	tokens, err := auth.NewTokenManager(
		secret,
		30*time.Minute,
	)
	if err != nil {
		return fmt.Errorf("initialize JWT: %w", err)
	}
	var adminID int64

	if raw := os.Getenv("GOMALL_PRODUCT_ADMIN_ID"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return errors.New("invalid product admin ID")
		}

		adminID = id
	}
	userRepo := mysqlstore.NewUserRepository(db)
	userService := user.NewService(userRepo, tokens)
	userHandler := httpapi.NewUserHandler(userService)

	productRepo := mysqlstore.NewProductRepository(db)
	productService := product.NewService(productRepo)
	productHandler := httpapi.NewProductHandler(productService)

	orderRepo := mysqlstore.NewOrderRepository(db)

	orderService := order.NewService(orderRepo)

	orderHandler := httpapi.NewOrderHandler(orderService)

	router := newRouter(
		productHandler,
		userHandler,
		orderHandler,
		tokens,
		httpapi.RequireProductAdmin(adminID, userService),
	)

	log.Println("Server starting on :8090")
	return http.ListenAndServe(":8090", router)

}
