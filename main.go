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
		return fmt.Errorf("failed to load .env file: %v", err)
	}
	dsn := os.Getenv("GOMALL_DSN")
	if dsn == "" {
		return fmt.Errorf("GOMALL_DSN environment variable is not set")
	}
	db, err := openDB(dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	router := newRouter(func(ctx context.Context, id int) (Product, error) {
		return findProductByID(ctx, db, id)
	})

	log.Println("Server starting on :8090")
	return http.ListenAndServe(":8090", router)

}
