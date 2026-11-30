// Package repository provides PostgreSQL data persistence and querying operations.
package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"yastat/internal/model"
)

const dbBatchChunkSize = 2000

// Repository handles database operations for users, statistics, and audit logs.
type Repository struct {
	pool *pgxpool.Pool
}

// New creates a new PostgreSQL repository instance.
func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// GetLastStatDate returns the most recent stat_date stored in user_daily_stats, or nil if the table is empty.
func (r *Repository) GetLastStatDate(ctx context.Context) (*time.Time, error) {
	var maxDate *time.Time

	err := r.pool.QueryRow(ctx, `SELECT MAX(stat_date) FROM user_daily_stats`).Scan(&maxDate)
	if err != nil {
		return nil, fmt.Errorf("query max stat_date: %w", err)
	}

	return maxDate, nil
}

// UpsertUsersAndStats batch-inserts or updates users and their daily service usage metrics.
func (r *Repository) UpsertUsersAndStats(ctx context.Context, items []model.YandexStatItem) error {
	if len(items) == 0 {
		return nil
	}

	uniqueUsers := make(map[string]model.YandexStatItem)

	for _, item := range items {
		uid := item.UserID.String()
		if uid != "" {
			uniqueUsers[uid] = item
		}
	}

	usersSlice := make([]model.YandexStatItem, 0, len(uniqueUsers))
	for _, u := range uniqueUsers {
		usersSlice = append(usersSlice, u)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if err := r.upsertUsersBatch(ctx, tx, usersSlice); err != nil {
		return fmt.Errorf("upsert users: %w", err)
	}

	if err := r.upsertStatsBatch(ctx, tx, items); err != nil {
		return fmt.Errorf("upsert daily stats: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func (r *Repository) upsertUsersBatch(ctx context.Context, tx pgx.Tx, users []model.YandexStatItem) error {
	const query = `
		INSERT INTO users (user_id, nickname, name, account_type, is_admin, is_manager, is_enabled, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, CURRENT_TIMESTAMP)
		ON CONFLICT (user_id) DO UPDATE SET
			nickname = EXCLUDED.nickname,
			name = EXCLUDED.name,
			account_type = EXCLUDED.account_type,
			is_admin = EXCLUDED.is_admin,
			is_manager = EXCLUDED.is_manager,
			is_enabled = EXCLUDED.is_enabled,
			updated_at = CURRENT_TIMESTAMP`

	for start := 0; start < len(users); start += dbBatchChunkSize {
		end := min(start+dbBatchChunkSize, len(users))
		chunk := users[start:end]
		batch := &pgx.Batch{}

		for _, u := range chunk {
			batch.Queue(
				query,
				u.UserID.String(),
				u.Nickname,
				u.Name,
				u.AccountType,
				u.IsAdmin,
				u.IsManager,
				u.IsEnabled,
			)
		}

		results := tx.SendBatch(ctx, batch)

		for range chunk {
			if _, err := results.Exec(); err != nil {
				_ = results.Close()

				return fmt.Errorf("exec user batch item: %w", err)
			}
		}

		if err := results.Close(); err != nil {
			return fmt.Errorf("close user batch: %w", err)
		}
	}

	return nil
}

func (r *Repository) upsertStatsBatch(ctx context.Context, tx pgx.Tx, items []model.YandexStatItem) error {
	const query = `
		INSERT INTO user_daily_stats (
			user_id, stat_date,
			mail_last_usage_date, mail_sent_letters_count, mail_received_letters_count, mail_read_letters_count, mail_replied_letters_count,
			disk_last_usage_date, disk_uploaded_files_count, disk_file_views_count, disk_downloaded_files_count,
			messenger_last_usage_date, messenger_calls_count, messenger_chats_created_count, messenger_channels_created_count,
			telemost_last_usage_date, telemost_conferences_count, telemost_conferences_created_count,
			telemost_conferences_total_time_minutes, telemost_live_streams_created_count, telemost_live_streams_count,
			telemost_conferences_average_time_minutes
		)
		VALUES (
			$1, $2,
			$3, $4, $5, $6, $7,
			$8, $9, $10, $11,
			$12, $13, $14, $15,
			$16, $17, $18, $19, $20, $21, $22
		)
		ON CONFLICT (user_id, stat_date) DO UPDATE SET
			mail_last_usage_date = EXCLUDED.mail_last_usage_date,
			mail_sent_letters_count = EXCLUDED.mail_sent_letters_count,
			mail_received_letters_count = EXCLUDED.mail_received_letters_count,
			mail_read_letters_count = EXCLUDED.mail_read_letters_count,
			mail_replied_letters_count = EXCLUDED.mail_replied_letters_count,
			disk_last_usage_date = EXCLUDED.disk_last_usage_date,
			disk_uploaded_files_count = EXCLUDED.disk_uploaded_files_count,
			disk_file_views_count = EXCLUDED.disk_file_views_count,
			disk_downloaded_files_count = EXCLUDED.disk_downloaded_files_count,
			messenger_last_usage_date = EXCLUDED.messenger_last_usage_date,
			messenger_calls_count = EXCLUDED.messenger_calls_count,
			messenger_chats_created_count = EXCLUDED.messenger_chats_created_count,
			messenger_channels_created_count = EXCLUDED.messenger_channels_created_count,
			telemost_last_usage_date = EXCLUDED.telemost_last_usage_date,
			telemost_conferences_count = EXCLUDED.telemost_conferences_count,
			telemost_conferences_created_count = EXCLUDED.telemost_conferences_created_count,
			telemost_conferences_total_time_minutes = EXCLUDED.telemost_conferences_total_time_minutes,
			telemost_live_streams_created_count = EXCLUDED.telemost_live_streams_created_count,
			telemost_live_streams_count = EXCLUDED.telemost_live_streams_count,
			telemost_conferences_average_time_minutes = EXCLUDED.telemost_conferences_average_time_minutes`

	for start := 0; start < len(items); start += dbBatchChunkSize {
		end := min(start+dbBatchChunkSize, len(items))
		chunk := items[start:end]
		batch := &pgx.Batch{}

		for _, item := range chunk {
			statDate, err := time.Parse("2006-01-02", item.Date)
			if err != nil {
				return fmt.Errorf("parse stat date %q: %w", item.Date, err)
			}

			batch.Queue(
				query,
				item.UserID.String(),
				statDate,
				parseNullableDate(item.MailLastUsageDate),
				item.MailSentLettersCount,
				item.MailReceivedLettersCount,
				item.MailReadLettersCount,
				item.MailRepliedLettersCount,
				parseNullableDate(item.DiskLastUsageDate),
				item.DiskUploadedFilesCount,
				item.DiskFileViewsCount,
				item.DiskDownloadedFilesCount,
				parseNullableDate(item.MessengerLastUsageDate),
				item.MessengerCallsCount,
				item.MessengerChatsCreatedCount,
				item.MessengerChannelsCreatedCount,
				parseNullableDate(item.TelemostLastUsageDate),
				item.TelemostConferencesCount,
				item.TelemostConferencesCreatedCount,
				item.TelemostConferencesTotalTimeMinutes,
				item.TelemostLiveStreamsCreatedCount,
				item.TelemostLiveStreamsCount,
				item.TelemostConferencesAvgTimeMinutes,
			)
		}

		results := tx.SendBatch(ctx, batch)

		for range chunk {
			if _, err := results.Exec(); err != nil {
				_ = results.Close()

				return fmt.Errorf("exec stat batch item: %w", err)
			}
		}

		if err := results.Close(); err != nil {
			return fmt.Errorf("close stat batch: %w", err)
		}
	}

	return nil
}

// GetLastAuditTimestamp returns the latest event_timestamp from audit_logs, or zero time if empty.
func (r *Repository) GetLastAuditTimestamp(ctx context.Context) (time.Time, error) {
	var maxTS *time.Time

	err := r.pool.QueryRow(ctx, `SELECT MAX(event_timestamp) FROM audit_logs`).Scan(&maxTS)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, fmt.Errorf("query max audit timestamp: %w", err)
	}

	if maxTS == nil {
		return time.Time{}, nil
	}

	return *maxTS, nil
}

// InsertAuditLogs batch-inserts security audit log records into PostgreSQL.
func (r *Repository) InsertAuditLogs(ctx context.Context, logs []model.AuditLog) error {
	if len(logs) == 0 {
		return nil
	}

	const query = `
		INSERT INTO audit_logs (user_id, event_type, event_timestamp, details)
		VALUES ($1, $2, $3, $4)`

	batch := &pgx.Batch{}

	for _, entry := range logs {
		rawDetails, err := json.Marshal(entry.Details)
		if err != nil {
			return fmt.Errorf("marshal audit details: %w", err)
		}

		batch.Queue(query, entry.UserID, entry.EventType, entry.EventTimestamp, rawDetails)
	}

	results := r.pool.SendBatch(ctx, batch)

	defer func() {
		_ = results.Close()
	}()

	for range logs {
		if _, err := results.Exec(); err != nil {
			return fmt.Errorf("exec audit log insert: %w", err)
		}
	}

	return nil
}

func parseNullableDate(raw string) *time.Time {
	if raw == "" {
		return nil
	}

	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return nil
	}

	return &t
}
