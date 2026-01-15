package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"url-shortener/internal/handler"
	"url-shortener/internal/storage"
)

func main() {
	port := flag.String("port", "8080", "Server port")
	baseURL := flag.String("base-url", "http://localhost:8080", "Base URL for short links")
	flag.Parse()

	store := storage.NewMemoryStore()
	h := handler.NewHandler(store, nil, "node-1", *baseURL)

	http.HandleFunc("/api/shorten", h.ShortenURL)
	http.HandleFunc("/api/stats/", h.Stats)
	http.HandleFunc("/health", h.HealthCheck)
	http.HandleFunc("/", h.RedirectURL)

	addr := ":" + *port
	log.Printf("URL Shortener starting on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
		os.Exit(1)
	}
}
