package main

import (
	"log"
	"net/http"
)

func main() {
	mux := newRouter()

	log.Println("Server starting on :8090")

	err := http.ListenAndServe(":8090", mux)
	if err != nil {
		log.Fatal(err)
	}
}
