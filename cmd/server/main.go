package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"url-shortener/internal/consistent"
	"url-shortener/internal/handler"
	"url-shortener/internal/storage"
)

func main() {
	var (
		port    = flag.String("port", "8080", "Server port")
		nodeID  = flag.String("node", "node-1", "Node identifier")
		baseURL = flag.String("base-url", "http://localhost:8080", "Base URL for short links")
	)
	flag.Parse()

	store := storage.NewMemoryStore()
	ring := consistent.NewRing(150)
	ring.AddNode(*nodeID)

	h := handler.NewHandler(store, ring, *nodeID, *baseURL)

	http.HandleFunc("/api/shorten", h.ShortenURL)
	http.HandleFunc("/api/stats/", h.Stats)
	http.HandleFunc("/health", h.HealthCheck)
	http.HandleFunc("/", h.RedirectURL)

	addr := ":" + *port
	log.Printf("URL Shortener starting on %s (Node: %s)", addr, *nodeID)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
		os.Exit(1)
	}
}
