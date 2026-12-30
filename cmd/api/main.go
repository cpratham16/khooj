package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/cpratham16/khooj/internal/health"
	"github.com/cpratham16/khooj/internal/local"
)

func main() {
	token, err := local.Read("secrets", "control_token")
	if errors.Is(err, os.ErrNotExist) {
		log.Print("Controls unavailable. Run go run ./cmd/setup and restart the API.")
	} else if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           handler(token, health.Core()),
		MaxHeaderBytes:    16 << 10,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       time.Minute,
	}
	log.Printf("Khooj API listening on http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
