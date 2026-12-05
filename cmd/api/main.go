package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/md-asharaf/olx-go/internal/config"
	"github.com/md-asharaf/olx-go/internal/db"
	"github.com/md-asharaf/olx-go/internal/handlers"
	"github.com/md-asharaf/olx-go/internal/middlewares"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
	}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config.Load", "error", err)
		os.Exit(1)
	}

	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		logger.Error("invalid log level", "level", cfg.LogLevel, "error", err)
		os.Exit(1)
	}

	logHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     level,
	})
	logger = slog.New(logHandler)

	db, err := db.Connect(cfg.DatabaseUrl)
	if err != nil {
		logger.Error("db.Connect", "error", err)
		os.Exit(1)
	}

	logger.Info("database Connected.")
	logger.Info("starting Olx Server...")
	mux := http.NewServeMux()

	productHandler := handlers.NewProductHandler(db, logger)

	mux.HandleFunc("GET /healthz", handlers.Health)
	mux.HandleFunc("GET /products", productHandler.List)
	mux.HandleFunc("DELETE /products/{id}", productHandler.Delete)
	mux.HandleFunc("POST /products/{id}", productHandler.Create)

	handler := middlewares.RequestId(mux)

	srv := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	logger.Info("server is running.", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		logger.Error("srv.ListenAndServe", "error", err.Error())
		os.Exit(1)
	}
}
