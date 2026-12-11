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
	if getenv("SEED", "on") != "off" {
		if n, err := store.SeedIfEmpty(); err != nil {
			log.Fatalf("seed: %v", err)
		} else if n > 0 {
			log.Printf("seeded %d demo tasks (set SEED=off to disable)", n)
		}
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
