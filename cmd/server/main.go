package main

import (
	"log"
	"net"
	"net/http"

	"go-multistage/internal/config"
	"go-multistage/internal/handlers"
)

func main() {
	cfg := config.Load()
	h := handlers.Handler{
		Config: cfg,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.Health)
	mux.HandleFunc("/info", h.Info)

	addr := net.JoinHostPort(cfg.AppHost, cfg.AppPort)

	log.Printf("starting server on %s", addr)

	err := http.ListenAndServe(addr, mux)
	if err != nil {
		log.Fatal(err)
	}
}
