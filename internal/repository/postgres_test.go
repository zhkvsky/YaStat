package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"yastat/internal/model"
)

func setupTestRepo(t *testing.T) *Repository {
	t.Helper()

	host := envOrDefault("DB_HOST", "localhost")
	port := envOrDefault("DB_PORT", "5432")
	user := envOrDefault("DB_USER", "admin")
	pass := envOrDefault("DB_PASSWORD", "admin123")

	adminDSN := fmt.Sprintf("postgres://%s:%s@%s:%s/postgres?sslmode=disable", user, pass, host, port)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	adminPool, err := pgxpool.New(ctx, adminDSN)
	if err != nil {
		t.Skipf("skipping repository tests: cannot create admin pool: %v", err)
	}

	defer adminPool.Close()

	if err := adminPool.Ping(ctx); err != nil {
		t.Skipf("skipping repository tests: postgres not reachable: %v", err)
	}

	if _, err := adminPool.Exec(ctx, "DROP DATABASE IF EXISTS yastat_test"); err != nil {
		t.Fatalf("drop test database: %v", err)
	}

	if _, err := adminPool.Exec(ctx, "CREATE DATABASE yastat_test"); err != nil {
		t.Fatalf("create test database: %v", err)
	}

	testDSN := fmt.Sprintf("postgres://%s:%s@%s:%s/yastat_test?sslmode=disable", user, pass, host, port)

	pool, err := pgxpool.New(ctx, testDSN)
	if err != nil {
		t.Fatalf("create test pool: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	schemaSQL, err := os.ReadFile(filepath.Join("..", "..", "init.sql"))
	if err != nil {
		t.Fatalf("read init.sql: %v", err)
	}

	if _, err := pool.Exec(ctx, string(schemaSQL)); err != nil {
		t.Fatalf("apply schema from init.sql: %v", err)
	}

	return New(pool)
}

func envOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}

	return fallback
}

func TestParseNullableDate(t *testing.T) {
	if got := parseNullableDate(""); got != nil {
		t.Errorf("expected nil for empty string, got %v", got)
	}

	if got := parseNullableDate("invalid-date"); got != nil {
		t.Errorf("expected nil for invalid date, got %v", got)
	}

	got := parseNullableDate("2026-11-30")
	if got == nil {
		t.Fatal("expected non-nil time for valid date")
	}

	expected := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	if !got.Equal(expected) {
		t.Errorf("expected %v, got %v", expected, *got)
	}
}

func TestRepository_UsersStatsAndAnalytics(t *testing.T) {
	repo := setupTestRepo(t)
	ctx := context.Background()

	// Empty DB checks
	lastDate, err := repo.GetLastStatDate(ctx)
	if err != nil {
		t.Fatalf("GetLastStatDate on empty db: %v", err)
	}

	if lastDate != nil {
		t.Errorf("expected nil lastDate on empty db, got %v", lastDate)
	}

	if err := repo.UpsertUsersAndStats(ctx, nil); err != nil {
		t.Fatalf("UpsertUsersAndStats with empty slice: %v", err)
	}

	// Seed 2 users across 2 days
	items := []model.YandexStatItem{
		{
			Date:                                "2026-11-29",
			UserID:                              "1001",
			Nickname:                            "a.smirnov",
			AccountType:                         "domain",
			Name:                                "Смирнов Алексей",
			IsAdmin:                             true,
			IsManager:                           true,
			IsEnabled:                           true,
			MailLastUsageDate:                   "2026-11-29",
			MailSentLettersCount:                20,
			MailReceivedLettersCount:            40,
			MailReadLettersCount:                35,
			MailRepliedLettersCount:             10,
			DiskLastUsageDate:                   "2026-11-29",
			DiskUploadedFilesCount:              5,
			DiskFileViewsCount:                  12,
			DiskDownloadedFilesCount:            3,
			MessengerLastUsageDate:              "2026-11-29",
			MessengerCallsCount:                 4,
			MessengerChatsCreatedCount:          2,
			MessengerChannelsCreatedCount:       1,
			TelemostLastUsageDate:               "2026-11-29",
			TelemostConferencesCount:            3,
			TelemostConferencesCreatedCount:     1,
			TelemostConferencesTotalTimeMinutes: 90,
			TelemostLiveStreamsCreatedCount:     0,
			TelemostLiveStreamsCount:            0,
			TelemostConferencesAvgTimeMinutes:   30,
		},
		{
			Date:                                "2026-11-30",
			UserID:                              "1001",
			Nickname:                            "a.smirnov",
			AccountType:                         "domain",
			Name:                                "Смирнов Алексей",
			IsAdmin:                             true,
			IsManager:                           true,
			IsEnabled:                           true,
			MailSentLettersCount:                15,
			MailReceivedLettersCount:            30,
			MailReadLettersCount:                25,
			TelemostConferencesCount:            2,
			TelemostConferencesTotalTimeMinutes: 60,
			TelemostConferencesAvgTimeMinutes:   30,
		},
		{
			Date:        "2026-11-30",
			UserID:      "1002",
			Nickname:    "e.kuznetsova",
			AccountType: "domain",
			Name:        "Кузнецова Елена",
			IsEnabled:   true,
		},
	}

	if err := repo.UpsertUsersAndStats(ctx, items); err != nil {
		t.Fatalf("UpsertUsersAndStats insert: %v", err)
	}

	// Verify ON CONFLICT update works cleanly
	items[0].MailSentLettersCount = 25
	if err := repo.UpsertUsersAndStats(ctx, items[:1]); err != nil {
		t.Fatalf("UpsertUsersAndStats conflict update: %v", err)
	}

	// Verify date bounds and last stat date
	minBound, maxBound, err := repo.GetDateBounds(ctx)
	if err != nil {
		t.Fatalf("GetDateBounds: %v", err)
	}

	if minBound.Format("2006-01-02") != "2026-11-29" || maxBound.Format("2006-01-02") != "2026-11-30" {
		t.Errorf("unexpected date bounds: %s .. %s", minBound.Format("2006-01-02"), maxBound.Format("2006-11-02"))
	}

	lastDate, err = repo.GetLastStatDate(ctx)
	if err != nil || lastDate == nil || lastDate.Format("2006-01-02") != "2026-11-30" {
		t.Fatalf("expected lastStatDate 2026-11-30, got %v (err=%v)", lastDate, err)
	}

	// Verify KPI summary
	kpi, err := repo.GetKPISummary(ctx, minBound, maxBound)
	if err != nil {
		t.Fatalf("GetKPISummary: %v", err)
	}

	if kpi.TotalUsers != 2 || kpi.ActiveUsers != 1 {
		t.Errorf("expected TotalUsers=2 ActiveUsers=1, got %+v", kpi)
	}

	if kpi.MailSent != 40 || kpi.TelemostMinutes != 150 {
		t.Errorf("expected MailSent=40 TelemostMinutes=150, got %+v", kpi)
	}

	// Verify Daily Chart (all users and single user)
	points, err := repo.GetDailyChart(ctx, minBound, maxBound, "")
	if err != nil {
		t.Fatalf("GetDailyChart all: %v", err)
	}

	if len(points) != 2 || points[0].MailSent != 25 || points[1].MailSent != 15 {
		t.Errorf("unexpected daily chart points: %+v", points)
	}

	userPoints, err := repo.GetDailyChart(ctx, minBound, maxBound, "1002")
	if err != nil || len(userPoints) != 1 {
		t.Fatalf("expected 1 chart point for user 1002, got %d (err=%v)", len(userPoints), err)
	}

	// Verify Users list search and sorting
	usersResp, err := repo.GetUsersWithStats(ctx, minBound, maxBound, "", 10, 0)
	if err != nil {
		t.Fatalf("GetUsersWithStats: %v", err)
	}

	if usersResp.Total != 2 || len(usersResp.Items) != 2 {
		t.Fatalf("expected 2 users, got %+v", usersResp)
	}

	if usersResp.Items[0].UserID != "1001" {
		t.Errorf("expected most active user 1001 first, got %s", usersResp.Items[0].UserID)
	}

	filteredUsers, err := repo.GetUsersWithStats(ctx, minBound, maxBound, "Кузнецова", 10, 0)
	if err != nil || filteredUsers.Total != 1 || filteredUsers.Items[0].UserID != "1002" {
		t.Fatalf("unexpected search result: %+v (err=%v)", filteredUsers, err)
	}

	// Verify UserDetail (found and not found)
	detail, err := repo.GetUserDetail(ctx, "1001", minBound, maxBound)
	if err != nil {
		t.Fatalf("GetUserDetail: %v", err)
	}

	if detail.User.Nickname != "a.smirnov" || len(detail.Stats) != 2 {
		t.Errorf("unexpected user detail: %+v", detail)
	}

	_, err = repo.GetUserDetail(ctx, "non-existent", minBound, maxBound)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("expected pgx.ErrNoRows for unknown user, got %v", err)
	}
}

func TestRepository_UpsertInvalidDateError(t *testing.T) {
	repo := setupTestRepo(t)

	err := repo.UpsertUsersAndStats(context.Background(), []model.YandexStatItem{
		{Date: "bad-date", UserID: "1001", Nickname: "test"},
	})
	if err == nil {
		t.Fatal("expected error when stat Date is invalid, got nil")
	}
}

func TestRepository_AuditLogs(t *testing.T) {
	repo := setupTestRepo(t)
	ctx := context.Background()

	emptyTS, err := repo.GetLastAuditTimestamp(ctx)
	if err != nil || !emptyTS.IsZero() {
		t.Fatalf("expected zero timestamp on empty audit_logs, got %v (err=%v)", emptyTS, err)
	}

	if err := repo.InsertAuditLogs(ctx, nil); err != nil {
		t.Fatalf("InsertAuditLogs empty slice: %v", err)
	}

	t1 := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 11, 30, 12, 30, 0, 0, time.UTC)

	logs := []model.AuditLog{
		{
			UserID:         "1001",
			EventType:      "disk:public_link_created",
			EventTimestamp: t1,
			Details:        map[string]any{"file": "/secret.pdf"},
		},
		{
			UserID:         "1002",
			EventType:      "mail:message_sent_external",
			EventTimestamp: t2,
			Details:        map[string]any{"recipient": "ext@example.com"},
		},
	}

	if err := repo.InsertAuditLogs(ctx, logs); err != nil {
		t.Fatalf("InsertAuditLogs: %v", err)
	}

	lastTS, err := repo.GetLastAuditTimestamp(ctx)
	if err != nil || !lastTS.Equal(t2) {
		t.Fatalf("expected last audit timestamp %v, got %v (err=%v)", t2, lastTS, err)
	}

	from := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 30, 23, 59, 59, 0, time.UTC)

	resp, err := repo.GetAuditLogs(ctx, from, to, "1001", "disk", 10, 0)
	if err != nil {
		t.Fatalf("GetAuditLogs: %v", err)
	}

	if resp.Total != 1 || len(resp.Items) != 1 {
		t.Fatalf("expected 1 filtered audit log, got %+v", resp)
	}

	if resp.Items[0].Details["file"] != "/secret.pdf" {
		t.Errorf("expected unmarshaled JSON details, got %+v", resp.Items[0].Details)
	}
}
