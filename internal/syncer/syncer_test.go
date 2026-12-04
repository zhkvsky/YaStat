package syncer

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"yastat/internal/model"
)

type mockYandexAPI struct {
	mu           sync.Mutex
	statsWindows [][2]string
	auditErr     error
}

func (m *mockYandexAPI) FetchUserStatistics(_ context.Context, _, startDate, endDate string) ([]model.YandexStatItem, error) {
	m.mu.Lock()
	m.statsWindows = append(m.statsWindows, [2]string{startDate, endDate})
	m.mu.Unlock()

	return []model.YandexStatItem{
		{
			Date:                 startDate,
			UserID:               "1130000001",
			Nickname:             "user1",
			MailSentLettersCount: 10,
		},
	}, nil
}

func (m *mockYandexAPI) FetchAuditLogs(_ context.Context, _, service string, _ time.Time) ([]map[string]any, error) {
	if m.auditErr != nil {
		return nil, m.auditErr
	}

	return []map[string]any{
		{
			"userUid":    "1130000001",
			"eventType":  "file_uploaded",
			"occurredAt": "2026-11-30T10:15:00Z",
			"service":    service,
		},
	}, nil
}

type mockSyncStore struct {
	mu           sync.Mutex
	lastStatDate *time.Time
	savedStats   []model.YandexStatItem
	savedAudits  []model.AuditLog
}

func (m *mockSyncStore) GetLastStatDate(_ context.Context) (*time.Time, error) {
	return m.lastStatDate, nil
}

func (m *mockSyncStore) UpsertUsersAndStats(_ context.Context, items []model.YandexStatItem) error {
	m.mu.Lock()
	m.savedStats = append(m.savedStats, items...)
	m.mu.Unlock()

	return nil
}

func (m *mockSyncStore) GetLastAuditTimestamp(_ context.Context) (time.Time, error) {
	return time.Time{}, nil
}

func (m *mockSyncStore) InsertAuditLogs(_ context.Context, logs []model.AuditLog) error {
	m.mu.Lock()
	m.savedAudits = append(m.savedAudits, logs...)
	m.mu.Unlock()

	return nil
}

func TestSyncer_RunOnce_ColdBackfillSplitsWindows(t *testing.T) {
	api := &mockYandexAPI{}
	store := &mockSyncStore{lastStatDate: nil}

	// 5 backfill days should be split into 2 chunks (3 days + 2 days)
	s := New(api, store, "7442832", 5)

	if err := s.RunOnce(context.Background()); err != nil {
		t.Fatalf("unexpected RunOnce error: %v", err)
	}

	if len(api.statsWindows) != 2 {
		t.Fatalf("expected 2 chunked API windows for 5 days, got %d (%+v)", len(api.statsWindows), api.statsWindows)
	}

	if len(store.savedStats) != 2 {
		t.Errorf("expected 2 persisted stat items, got %d", len(store.savedStats))
	}

	// 2 services ("disk" and "mail") * 1 event each = 2 audit logs
	if len(store.savedAudits) != 2 {
		t.Fatalf("expected 2 audit logs, got %d", len(store.savedAudits))
	}

	if store.savedAudits[0].EventType != "disk:file_uploaded" {
		t.Errorf("expected prefixed event type disk:file_uploaded, got %s", store.savedAudits[0].EventType)
	}
}

func TestSyncer_RunOnce_ContinuesWhenAuditForbidden(t *testing.T) {
	api := &mockYandexAPI{
		auditErr: errors.New("unexpected status 403: Forbidden"),
	}
	store := &mockSyncStore{lastStatDate: nil}

	s := New(api, store, "7442832", 2)

	if err := s.RunOnce(context.Background()); err != nil {
		t.Fatalf("expected RunOnce to succeed despite audit 403 warning, got: %v", err)
	}

	if len(store.savedStats) != 1 {
		t.Errorf("expected statistics to be saved even when audit fails, got %d", len(store.savedStats))
	}

	if len(store.savedAudits) != 0 {
		t.Errorf("expected 0 audit logs when API returns 403, got %d", len(store.savedAudits))
	}
}
