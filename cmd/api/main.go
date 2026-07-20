package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/ricoputrap/internal/auth"
	"github.com/ricoputrap/internal/config"
	"github.com/ricoputrap/internal/db"
	"github.com/ricoputrap/internal/handlers"
	"github.com/ricoputrap/internal/middleware"
	"github.com/ricoputrap/internal/models"
	"github.com/ricoputrap/internal/store"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	pool, err := db.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer pool.Close()

	userStore := store.NewUserStore(pool)
	tokens := auth.NewTokenService(cfg.JWTSecret)
	authHandlers := handlers.NewAuthHandlers(userStore, tokens)

	mux := http.NewServeMux()

	// public
	mux.HandleFunc("POST /register", authHandlers.Register)
	mux.HandleFunc("POST /login", authHandlers.Login)

	// authenticated (any role)
	mux.Handle("GET /me", middleware.Chain(
		http.HandlerFunc(authHandlers.Me),
		middleware.Auth(tokens),
	))

	// authenticated + admin role only
	mux.Handle("GET /admin", middleware.Chain(
		http.HandlerFunc(handlers.AdminOnly),
		middleware.Auth(tokens),
		middleware.RequireRole(models.RoleAdmin),
	))

	handler := middleware.Logging(mux)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
}
