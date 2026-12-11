package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	addr := getenv("ADDR", ":8080")
	store, err := NewStore(getenv("DATA_FILE", "tasks.json"))
	if err != nil {
		log.Fatalf("load store: %v", err)
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           NewRouter(store),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("taskboard API listening on %s", addr)
	log.Fatal(srv.ListenAndServe())
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
