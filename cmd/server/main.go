// Package main is the entry point for the YaStat server application.
package main

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"yastat/internal/config"
	"yastat/internal/yandex"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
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

	endDate := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	startDate := time.Now().AddDate(0, 0, -7).Format("2006-01-02")

	stats, err := yaClient.FetchUserStatistics(ctx, orgID, startDate, endDate)
	if err != nil {
		log.Fatalf("failed to fetch user statistics: %v", err)
	}

	log.Printf("org_id=%s: fetched %d daily stat records (%s .. %s)", orgID, len(stats), startDate, endDate)
}
