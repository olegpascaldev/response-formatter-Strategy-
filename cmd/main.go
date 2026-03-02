package main

import (
	"log"
	"net/http"
	"response-formatter/internal/server"
)

func main() {
	mux := server.Setup()
	log.Println("Server started on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
