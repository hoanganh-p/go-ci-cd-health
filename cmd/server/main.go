package main

import (
	"log"
	"net/http"

	"github.com/hoanganh.p/go-ci-cd-health/internal/config"
	"github.com/hoanganh.p/go-ci-cd-health/internal/handler"
)

func main() {
	cfg := config.Load()

	mux := http.NewServeMux()
	mux.Handle("/health", handler.Health())

	log.Printf("Starting server on :%s (env: %s)", cfg.Port, cfg.Env)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}
