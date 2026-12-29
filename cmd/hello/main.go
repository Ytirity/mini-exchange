package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := flag.String("port", "19081", "port to listen on")
	flag.Parse()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[Instance :%s] Обработан запрос от %s", *port, r.RemoteAddr)
		fmt.Fprintf(w, "Привет от инстанса на порту %s!\n", *port)
	})

	addr := "127.0.0.1:" + *port
	log.Printf("Запускаю инстанс на %s...", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
