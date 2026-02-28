package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func jsonResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, map[string]string{"service": "test-go-fullstack-backend"})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, map[string]string{"status": "ok"})
}

func itemsHandler(w http.ResponseWriter, r *http.Request) {
	type Item struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	items := []Item{
		{ID: 1, Name: "Go Item"},
	}
	jsonResponse(w, items)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL != "" {
		log.Printf("DATABASE_URL is set")
	} else {
		log.Printf("DATABASE_URL is not set")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", withCORS(rootHandler))
	mux.HandleFunc("/health", withCORS(healthHandler))
	mux.HandleFunc("/api/items", withCORS(itemsHandler))

	addr := ":" + port
	log.Printf("Starting server on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
