// Package syncer coordinates data ingestion from Yandex 360 API into PostgreSQL.
package syncer

import (
	"context"
	"fmt"
	"log"
	"time"

	"yastat/internal/model"
)

const chunkWindowDays = 3

// YandexAPI defines external Yandex 360 API operations required by Syncer.
type YandexAPI interface {
	FetchUserStatistics(ctx context.Context, orgID, startDate, endDate string) ([]model.YandexStatItem, error)
	FetchAuditLogs(ctx context.Context, orgID, service string, after time.Time) ([]map[string]any, error)
}

// SyncStore defines database persistence operations required by Syncer.
type SyncStore interface {
	GetLastStatDate(ctx context.Context) (*time.Time, error)
	UpsertUsersAndStats(ctx context.Context, items []model.YandexStatItem) error
	GetLastAuditTimestamp(ctx context.Context) (time.Time, error)
	InsertAuditLogs(ctx context.Context, logs []model.AuditLog) error
}

// Syncer manages incremental and periodic synchronization of statistics and audit logs.
type Syncer struct {
	yaClient     YandexAPI
	repo         SyncStore
	orgID        string
	backfillDays int
}

// New creates a new Syncer instance.
func New(yaClient YandexAPI, repo SyncStore, orgID string, backfillDays int) *Syncer {
	if backfillDays <= 0 {
		backfillDays = 7
	}

	return &Syncer{
		yaClient:     yaClient,
		repo:         repo,
		orgID:        orgID,
		backfillDays: backfillDays,
	}
}

// RunOnce executes an incremental synchronization cycle for statistics and audit logs.
func (s *Syncer) RunOnce(ctx context.Context) error {
	yesterday := truncateToDay(time.Now().UTC().AddDate(0, 0, -1))

	lastDate, err := s.repo.GetLastStatDate(ctx)
	if err != nil {
		return fmt.Errorf("get last stat date: %w", err)
	}

	var startDate time.Time

	if lastDate == nil {
		startDate = yesterday.AddDate(0, 0, -(s.backfillDays - 1))
		log.Printf("database is empty, backfilling %d days starting from %s", s.backfillDays, startDate.Format("2006-01-02"))
	} else {
		startDate = truncateToDay(*lastDate)
		log.Printf("resuming statistics sync from %s to %s", startDate.Format("2006-01-02"), yesterday.Format("2006-01-02"))
	}

	if err := s.syncStatisticsRange(ctx, startDate, yesterday); err != nil {
		return fmt.Errorf("sync statistics: %w", err)
	}

	s.syncAuditLogs(ctx)

	return nil
}

// SyncLastDays synchronizes statistics and audit logs for the last N completed days.
func (s *Syncer) SyncLastDays(ctx context.Context, days int) error {
	if days <= 0 {
		return s.RunOnce(ctx)
	}

	yesterday := truncateToDay(time.Now().UTC().AddDate(0, 0, -1))
	startDate := yesterday.AddDate(0, 0, -(days - 1))

	log.Printf("running explicit sync for last %d days (%s .. %s)", days, startDate.Format("2006-01-02"), yesterday.Format("2006-01-02"))

	if err := s.syncStatisticsRange(ctx, startDate, yesterday); err != nil {
		return fmt.Errorf("sync statistics range: %w", err)
	}

	s.syncAuditLogs(ctx)

	return nil
}

// StartScheduler runs periodic synchronization at the specified interval until the context is canceled.
func (s *Syncer) StartScheduler(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("sync scheduler stopped")

			return
		case <-ticker.C:
			log.Println("starting scheduled Yandex 360 sync")

			if err := s.RunOnce(ctx); err != nil {
				log.Printf("scheduled sync failed: %v", err)
			}
		}
	}
}

func (s *Syncer) syncStatisticsRange(ctx context.Context, startDate, endDate time.Time) error {
	if startDate.After(endDate) {
		log.Println("statistics are already up to date")

		return nil
	}

	for cursor := startDate; !cursor.After(endDate); cursor = cursor.AddDate(0, 0, chunkWindowDays) {
		chunkEnd := cursor.AddDate(0, 0, chunkWindowDays-1)
		if chunkEnd.After(endDate) {
			chunkEnd = endDate
		}

		fromStr := cursor.Format("2006-01-02")
		toStr := chunkEnd.Format("2006-01-02")

		log.Printf("syncing statistics window %s .. %s", fromStr, toStr)

		items, err := s.yaClient.FetchUserStatistics(ctx, s.orgID, fromStr, toStr)
		if err != nil {
			return fmt.Errorf("fetch stats %s..%s: %w", fromStr, toStr, err)
		}

		if err := s.repo.UpsertUsersAndStats(ctx, items); err != nil {
			return fmt.Errorf("persist stats %s..%s: %w", fromStr, toStr, err)
		}

		log.Printf("saved %d records for window %s .. %s", len(items), fromStr, toStr)
	}

	return nil
}

func (s *Syncer) syncAuditLogs(ctx context.Context) {
	lastTS, err := s.repo.GetLastAuditTimestamp(ctx)
	if err != nil {
		log.Printf("warning: failed to read last audit timestamp: %v", err)

		return
	}

	if lastTS.IsZero() {
		lastTS = time.Now().UTC().AddDate(0, 0, -7)
	}

	for _, service := range []string{"disk", "mail"} {
		events, err := s.yaClient.FetchAuditLogs(ctx, s.orgID, service, lastTS)
		if err != nil {
			log.Printf("warning: failed to fetch %s audit logs: %v", service, err)

			continue
		}

		parsed := parseAuditEvents(service, events)

		if err := s.repo.InsertAuditLogs(ctx, parsed); err != nil {
			log.Printf("warning: failed to save %s audit logs: %v", service, err)

			continue
		}

		log.Printf("saved %d %s audit log events", len(parsed), service)
	}
}

func parseAuditEvents(service string, rawEvents []map[string]any) []model.AuditLog {
	result := make([]model.AuditLog, 0, len(rawEvents))

	for _, ev := range rawEvents {
		userID := extractString(ev, "userUid", "uid", "user_id")
		eventType := extractString(ev, "eventType", "type", "event")

		if eventType == "" {
			eventType = service + "_event"
		} else {
			eventType = service + ":" + eventType
		}

		ts := extractTimestamp(ev, "occurredAt", "date", "timestamp")

		result = append(result, model.AuditLog{
			UserID:         userID,
			EventType:      eventType,
			EventTimestamp: ts,
			Details:        ev,
		})
	}

	return result
}

func extractString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if val, ok := m[k]; ok && val != nil {
			return fmt.Sprintf("%v", val)
		}
	}

	return ""
}

func extractTimestamp(m map[string]any, keys ...string) time.Time {
	for _, k := range keys {
		if val, ok := m[k]; ok {
			if str, isStr := val.(string); isStr {
				if parsed, err := time.Parse(time.RFC3339, str); err == nil {
					return parsed
				}

				if parsed, err := time.Parse(time.RFC3339Nano, str); err == nil {
					return parsed
				}
			}
		}
	}

	return time.Now().UTC()
}

func truncateToDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
