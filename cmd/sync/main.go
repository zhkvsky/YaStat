// Package main provides a standalone CLI worker to synchronize Yandex 360 data into PostgreSQL.
package main

import (
	"context"
	"flag"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"yastat/internal/config"
	"yastat/internal/repository"
	"yastat/internal/syncer"
	"yastat/internal/yandex"
)

func main() {
	days := flag.Int("days", 0, "number of past days to sync (0 = automatic incremental sync)")

	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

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

	if *days > 0 {
		err = dataSyncer.SyncLastDays(ctx, *days)
	} else {
		err = dataSyncer.RunOnce(ctx)
	}

	if err != nil {
		log.Fatalf("synchronization failed: %v", err)
	}

	log.Println("synchronization completed successfully")
}
