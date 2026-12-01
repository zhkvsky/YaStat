// Package main is the entry point for the YaStat web server application.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"yastat/internal/config"
	"yastat/internal/handler"
	"yastat/internal/repository"
	"yastat/internal/syncer"
	"yastat/internal/yandex"
)

const (
	syncInterval     = 24 * time.Hour
	shutdownTimeout  = 10 * time.Second
	readHeaderTimout = 5 * time.Second
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DBDSN())
	if err != nil {
		log.Fatalf("failed to create database pool: %v", err)
	}

	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	yaClient := yandex.NewClient(cfg.YandexToken)

	orgID, err := yaClient.ResolveOrgID(ctx, cfg.YandexOrgID)
	if err != nil {
		log.Fatalf("failed to resolve organization ID: %v", err)
	}

	repo := repository.New(pool)
	dataSyncer := syncer.New(yaClient, repo, orgID, cfg.BackfillDays)

	go dataSyncer.StartScheduler(ctx, syncInterval)

	apiHandler := handler.New(repo)
	mux := http.NewServeMux()
	apiHandler.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: readHeaderTimout,
	}

	go func() {
		log.Printf("YaStat web server listening on http://localhost:%s", cfg.Port)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down server gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}
}
