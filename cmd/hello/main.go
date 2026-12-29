package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

type HelloRequest struct {
	UserName string `json:"user_name"`
}

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:19081"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("POST /hello", func(w http.ResponseWriter, r *http.Request) {
		var req HelloRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if req.UserName == "" {
			http.Error(w, "user_name is required", http.StatusBadRequest)
			return
		}

		log.Printf("[%s] Приветствуем пользователя: %s", addr, req.UserName)
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "Hello %s!\n", req.UserName)
	})

	log.Printf("Hello Service listening on %s...", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
