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

// GetDateBounds returns the minimum and maximum stat_date present in user_daily_stats.
func (r *Repository) GetDateBounds(ctx context.Context) (time.Time, time.Time, error) {
	var minDate, maxDate *time.Time

	err := r.pool.QueryRow(ctx, `SELECT MIN(stat_date), MAX(stat_date) FROM user_daily_stats`).Scan(&minDate, &maxDate)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("query date bounds: %w", err)
	}

	if minDate == nil || maxDate == nil {
		yesterday := time.Now().UTC().AddDate(0, 0, -1)

		return yesterday, yesterday, nil
	}

	return *minDate, *maxDate, nil
}

// GetKPISummary calculates aggregated metrics for the specified date range.
func (r *Repository) GetKPISummary(ctx context.Context, from, to time.Time) (model.KPISummary, error) {
	var summary model.KPISummary

	minDate, maxDate, err := r.GetDateBounds(ctx)
	if err != nil {
		return summary, err
	}

	summary.MinDate = minDate.Format("2006-01-02")
	summary.MaxDate = maxDate.Format("2006-01-02")

	err = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&summary.TotalUsers)
	if err != nil {
		return summary, fmt.Errorf("count total users: %w", err)
	}

	const statsQuery = `
		SELECT
			COUNT(DISTINCT user_id) FILTER (
				WHERE mail_sent_letters_count > 0
				   OR mail_read_letters_count > 0
				   OR disk_uploaded_files_count > 0
				   OR disk_downloaded_files_count > 0
				   OR disk_file_views_count > 0
				   OR messenger_calls_count > 0
				   OR messenger_chats_created_count > 0
				   OR telemost_conferences_count > 0
			),
			COALESCE(SUM(mail_sent_letters_count), 0),
			COALESCE(SUM(mail_received_letters_count), 0),
			COALESCE(SUM(mail_read_letters_count), 0),
			COALESCE(SUM(mail_replied_letters_count), 0),
			COALESCE(SUM(disk_uploaded_files_count), 0),
			COALESCE(SUM(disk_downloaded_files_count), 0),
			COALESCE(SUM(disk_file_views_count), 0),
			COALESCE(SUM(messenger_calls_count), 0),
			COALESCE(SUM(messenger_chats_created_count), 0),
			COALESCE(SUM(messenger_channels_created_count), 0),
			COALESCE(SUM(telemost_conferences_count), 0),
			COALESCE(SUM(telemost_conferences_created_count), 0),
			COALESCE(SUM(telemost_conferences_total_time_minutes), 0),
			COALESCE(ROUND(AVG(NULLIF(telemost_conferences_average_time_minutes, 0))), 0)::BIGINT,
			COALESCE(SUM(telemost_live_streams_count + telemost_live_streams_created_count), 0)
		FROM user_daily_stats
		WHERE stat_date BETWEEN $1 AND $2`

	err = r.pool.QueryRow(ctx, statsQuery, from, to).Scan(
		&summary.ActiveUsers,
		&summary.MailSent,
		&summary.MailReceived,
		&summary.MailRead,
		&summary.MailReplied,
		&summary.DiskUploaded,
		&summary.DiskDownloaded,
		&summary.DiskViews,
		&summary.MessengerCalls,
		&summary.MessengerChats,
		&summary.MessengerChannels,
		&summary.TelemostConferences,
		&summary.TelemostCreated,
		&summary.TelemostMinutes,
		&summary.TelemostAvgMinutes,
		&summary.TelemostStreams,
	)
	if err != nil {
		return summary, fmt.Errorf("query kpi summary: %w", err)
	}

	return summary, nil
}

// GetDailyChart returns daily aggregated activity metrics, optionally filtered by user_id.
func (r *Repository) GetDailyChart(ctx context.Context, from, to time.Time, userID string) ([]model.DailyChartPoint, error) {
	const query = `
		SELECT
			stat_date,
			COALESCE(SUM(mail_sent_letters_count), 0),
			COALESCE(SUM(mail_read_letters_count), 0),
			COALESCE(SUM(disk_uploaded_files_count), 0),
			COALESCE(SUM(disk_downloaded_files_count), 0),
			COALESCE(SUM(disk_file_views_count), 0),
			COALESCE(SUM(messenger_calls_count), 0),
			COALESCE(SUM(messenger_chats_created_count), 0),
			COALESCE(SUM(telemost_conferences_count), 0),
			COALESCE(SUM(telemost_conferences_total_time_minutes), 0)
		FROM user_daily_stats
		WHERE stat_date BETWEEN $1 AND $2
		  AND ($3 = '' OR user_id = $3)
		GROUP BY stat_date
		ORDER BY stat_date ASC`

	rows, err := r.pool.Query(ctx, query, from, to, userID)
	if err != nil {
		return nil, fmt.Errorf("query daily chart: %w", err)
	}

	defer rows.Close()

	points := make([]model.DailyChartPoint, 0)

	for rows.Next() {
		var (
			pt   model.DailyChartPoint
			date time.Time
		)

		err := rows.Scan(
			&date,
			&pt.MailSent,
			&pt.MailRead,
			&pt.DiskUploaded,
			&pt.DiskDownloaded,
			&pt.DiskViews,
			&pt.MessengerCalls,
			&pt.MessengerChats,
			&pt.TelemostConferences,
			&pt.TelemostMinutes,
		)
		if err != nil {
			return nil, fmt.Errorf("scan daily chart point: %w", err)
		}

		pt.Date = date.Format("2006-01-02")
		points = append(points, pt)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate daily chart rows: %w", err)
	}

	return points, nil
}

// GetUsersWithStats returns paginated users ranked by total activity within the given date range.
func (r *Repository) GetUsersWithStats(ctx context.Context, from, to time.Time, search string, limit, offset int) (model.UsersListResponse, error) {
	var resp model.UsersListResponse

	const countQuery = `
		SELECT COUNT(*)
		FROM users u
		WHERE ($1 = '' OR u.name ILIKE '%' || $1 || '%' OR u.nickname ILIKE '%' || $1 || '%' OR u.user_id = $1)`

	if err := r.pool.QueryRow(ctx, countQuery, search).Scan(&resp.Total); err != nil {
		return resp, fmt.Errorf("count filtered users: %w", err)
	}

	const listQuery = `
		SELECT
			u.user_id,
			u.nickname,
			u.name,
			COALESCE(u.account_type, ''),
			u.is_admin,
			u.is_manager,
			u.is_enabled,
			COALESCE(SUM(s.mail_sent_letters_count), 0) AS mail_sent,
			COALESCE(SUM(s.mail_received_letters_count), 0) AS mail_received,
			COALESCE(SUM(s.disk_uploaded_files_count + s.disk_downloaded_files_count + s.disk_file_views_count), 0) AS disk_actions,
			COALESCE(SUM(s.messenger_calls_count), 0) AS messenger_calls,
			COALESCE(SUM(s.messenger_chats_created_count), 0) AS messenger_chats,
			COALESCE(SUM(s.telemost_conferences_count), 0) AS telemost_count,
			COALESCE(SUM(s.telemost_conferences_total_time_minutes), 0) AS telemost_minutes
		FROM users u
		LEFT JOIN user_daily_stats s ON u.user_id = s.user_id AND s.stat_date BETWEEN $1 AND $2
		WHERE ($3 = '' OR u.name ILIKE '%' || $3 || '%' OR u.nickname ILIKE '%' || $3 || '%' OR u.user_id = $3)
		GROUP BY u.user_id
		ORDER BY (
			COALESCE(SUM(s.mail_sent_letters_count), 0) +
			COALESCE(SUM(s.disk_uploaded_files_count + s.disk_downloaded_files_count + s.disk_file_views_count), 0) +
			COALESCE(SUM(s.messenger_calls_count), 0) +
			COALESCE(SUM(s.telemost_conferences_total_time_minutes), 0)
		) DESC, u.name ASC
		LIMIT $4 OFFSET $5`

	rows, err := r.pool.Query(ctx, listQuery, from, to, search, limit, offset)
	if err != nil {
		return resp, fmt.Errorf("query users list: %w", err)
	}

	defer rows.Close()

	resp.Items = make([]model.UserSummary, 0)

	for rows.Next() {
		var item model.UserSummary

		err := rows.Scan(
			&item.UserID,
			&item.Nickname,
			&item.Name,
			&item.AccountType,
			&item.IsAdmin,
			&item.IsManager,
			&item.IsEnabled,
			&item.MailSent,
			&item.MailReceived,
			&item.DiskActions,
			&item.MessengerCalls,
			&item.MessengerChats,
			&item.TelemostCount,
			&item.TelemostMinutes,
		)
		if err != nil {
			return resp, fmt.Errorf("scan user summary: %w", err)
		}

		resp.Items = append(resp.Items, item)
	}

	if err := rows.Err(); err != nil {
		return resp, fmt.Errorf("iterate user summary rows: %w", err)
	}

	return resp, nil
}

// GetUserDetail returns a single user's profile and daily activity records for the given period.
func (r *Repository) GetUserDetail(ctx context.Context, userID string, from, to time.Time) (model.UserDetailResponse, error) {
	var resp model.UserDetailResponse

	const userQuery = `
		SELECT user_id, nickname, name, COALESCE(account_type, ''), is_admin, is_manager, is_enabled, updated_at
		FROM users
		WHERE user_id = $1`

	err := r.pool.QueryRow(ctx, userQuery, userID).Scan(
		&resp.User.UserID,
		&resp.User.Nickname,
		&resp.User.Name,
		&resp.User.AccountType,
		&resp.User.IsAdmin,
		&resp.User.IsManager,
		&resp.User.IsEnabled,
		&resp.User.UpdatedAt,
	)
	if err != nil {
		return resp, fmt.Errorf("query user by id: %w", err)
	}

	const statsQuery = `
		SELECT
			id, user_id, stat_date,
			mail_last_usage_date, mail_sent_letters_count, mail_received_letters_count, mail_read_letters_count, mail_replied_letters_count,
			disk_last_usage_date, disk_uploaded_files_count, disk_file_views_count, disk_downloaded_files_count,
			messenger_last_usage_date, messenger_calls_count, messenger_chats_created_count, messenger_channels_created_count,
			telemost_last_usage_date, telemost_conferences_count, telemost_conferences_created_count,
			telemost_conferences_total_time_minutes, telemost_live_streams_created_count, telemost_live_streams_count,
			telemost_conferences_average_time_minutes
		FROM user_daily_stats
		WHERE user_id = $1 AND stat_date BETWEEN $2 AND $3
		ORDER BY stat_date ASC`

	rows, err := r.pool.Query(ctx, statsQuery, userID, from, to)
	if err != nil {
		return resp, fmt.Errorf("query user daily stats: %w", err)
	}

	defer rows.Close()

	resp.Stats = make([]model.UserDailyStat, 0)

	for rows.Next() {
		var st model.UserDailyStat

		err := rows.Scan(
			&st.ID,
			&st.UserID,
			&st.StatDate,
			&st.MailLastUsageDate,
			&st.MailSentLettersCount,
			&st.MailReceivedLettersCnt,
			&st.MailReadLettersCount,
			&st.MailRepliedLettersCnt,
			&st.DiskLastUsageDate,
			&st.DiskUploadedFilesCount,
			&st.DiskFileViewsCount,
			&st.DiskDownloadedFilesCnt,
			&st.MessengerLastUsageDate,
			&st.MessengerCallsCount,
			&st.MessengerChatsCreatedCount,
			&st.MessengerChannelsCreatedCnt,
			&st.TelemostLastUsageDate,
			&st.TelemostConferencesCount,
			&st.TelemostConferencesCreatedCount,
			&st.TelemostConferencesTotalTimeMinutes,
			&st.TelemostLiveStreamsCreatedCount,
			&st.TelemostLiveStreamsCount,
			&st.TelemostConferencesAvgTimeMinutes,
		)
		if err != nil {
			return resp, fmt.Errorf("scan user daily stat: %w", err)
		}

		resp.Stats = append(resp.Stats, st)
	}

	if err := rows.Err(); err != nil {
		return resp, fmt.Errorf("iterate user daily stats: %w", err)
	}

	return resp, nil
}

// GetAuditLogs returns paginated security audit logs filtered by user, event type, and timestamp bounds.
func (r *Repository) GetAuditLogs(ctx context.Context, from, to time.Time, userID, eventType string, limit, offset int) (model.AuditLogsResponse, error) {
	var resp model.AuditLogsResponse

	const countQuery = `
		SELECT COUNT(*)
		FROM audit_logs
		WHERE event_timestamp BETWEEN $1 AND $2
		  AND ($3 = '' OR user_id = $3)
		  AND ($4 = '' OR event_type ILIKE '%' || $4 || '%')`

	err := r.pool.QueryRow(ctx, countQuery, from, to, userID, eventType).Scan(&resp.Total)
	if err != nil {
		return resp, fmt.Errorf("count audit logs: %w", err)
	}

	const listQuery = `
		SELECT id, COALESCE(user_id, ''), event_type, event_timestamp, details
		FROM audit_logs
		WHERE event_timestamp BETWEEN $1 AND $2
		  AND ($3 = '' OR user_id = $3)
		  AND ($4 = '' OR event_type ILIKE '%' || $4 || '%')
		ORDER BY event_timestamp DESC
		LIMIT $5 OFFSET $6`

	rows, err := r.pool.Query(ctx, listQuery, from, to, userID, eventType, limit, offset)
	if err != nil {
		return resp, fmt.Errorf("query audit logs: %w", err)
	}

	defer rows.Close()

	resp.Items = make([]model.AuditLog, 0)

	for rows.Next() {
		var (
			entry      model.AuditLog
			rawDetails []byte
		)

		err := rows.Scan(&entry.ID, &entry.UserID, &entry.EventType, &entry.EventTimestamp, &rawDetails)
		if err != nil {
			return resp, fmt.Errorf("scan audit log: %w", err)
		}

		if len(rawDetails) > 0 {
			_ = json.Unmarshal(rawDetails, &entry.Details)
		}

		resp.Items = append(resp.Items, entry)
	}

	if err := rows.Err(); err != nil {
		return resp, fmt.Errorf("iterate audit logs: %w", err)
	}

	return resp, nil
}
