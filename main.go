package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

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

	router := newRouter(
		func(ctx context.Context, id int) (Product, error) {
			return findProductByID(ctx, sqlDB, id)
		},
		func(ctx context.Context, user *User) error {
			return createUser(ctx, db, user)
		},
	)

	log.Println("Server starting on :8090")
	return http.ListenAndServe(":8090", router)

}
