package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"pollfy/internal/handler"
	"pollfy/internal/repository/postgres"
	"pollfy/internal/service"
	"pollfy/migrations"
)

func main() {
	if err := run(); err != nil {
		slog.Error("API stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL é obrigatória")
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}
	if env != "development" && env != "production" {
		return errors.New("APP_ENV deve ser development ou production")
	}
	proxies, err := handler.ParseTrustedProxies(os.Getenv("TRUSTED_PROXY_CIDRS"))
	if err != nil {
		return fmt.Errorf("TRUSTED_PROXY_CIDRS: %w", err)
	}
	origins, err := handler.ParseOrigins(os.Getenv("CORS_ALLOWED_ORIGINS"), env == "production")
	if err != nil {
		return err
	}
	sameSite, err := handler.ParseCookieSameSite(os.Getenv("COOKIE_SAME_SITE"), env == "production")
	if err != nil {
		return err
	}
	maxConns := 4
	if value := os.Getenv("DB_MAX_CONNS"); value != "" {
		maxConns, err = strconv.Atoi(value)
		if err != nil || maxConns < 1 || maxConns > 16 {
			return errors.New("DB_MAX_CONNS must be between 1 and 16")
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	// No listening socket exists until all versioned migrations have succeeded.
	if err := migrations.Up(startup, databaseURL); err != nil {
		return fmt.Errorf("migrations: %w", err)
	}
	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return err
	}
	poolConfig.MaxConns = int32(maxConns)
	poolConfig.MinConns = 0
	poolConfig.MaxConnIdleTime = 5 * time.Minute
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.ConnConfig.ConnectTimeout = 5 * time.Second
	pool, err := pgxpool.NewWithConfig(startup, poolConfig)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := pool.Ping(startup); err != nil {
		return err
	}
	server := &http.Server{Addr: addr, Handler: handler.NewConfigured(service.New(postgres.New(pool)), pool.Ping, env == "production", proxies, origins, sameSite),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	errorsCh := make(chan error, 1)
	go func() { slog.Info("API ready", "addr", addr, "environment", env); errorsCh <- server.ListenAndServe() }()
	select {
	case err := <-errorsCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return err
		}
	}
	return nil
}
