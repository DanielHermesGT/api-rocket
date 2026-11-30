package main

import (
	"log/slog"
	"net/http"
	"os"
	User "projeto-opt/internal"
	"time"
)

func main() {

	if err := run(); err != nil {
		slog.Error("Failed to execute code", "error", err)
		os.Exit(1)
	}
}

func run() error {
	app := User.NewApplication()
	h := User.NewHandler(app)

	s := http.Server{
		ReadTimeout:  10 * time.Second,
		IdleTimeout:  time.Minute,
		WriteTimeout: 10 * time.Second,
		Addr:         ":8080",
		Handler:      h,
	}

	if err := s.ListenAndServe(); err != nil {
		return nil
	}
	return nil
}
