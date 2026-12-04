package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"yastat/internal/model"
)

type mockStore struct {
	kpiSummary model.KPISummary
	kpiErr     error
	chartPts   []model.DailyChartPoint
	usersResp  model.UsersListResponse
	userDetail model.UserDetailResponse
	userErr    error
	auditResp  model.AuditLogsResponse

	lastSearch    string
	lastLimit     int
	lastOffset    int
	lastAuditUser string
	lastAuditType string
}

func (m *mockStore) GetDateBounds(_ context.Context) (time.Time, time.Time, error) {
	from := time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)

	return from, to, nil
}

func (m *mockStore) GetKPISummary(_ context.Context, _, _ time.Time) (model.KPISummary, error) {
	return m.kpiSummary, m.kpiErr
}

func (m *mockStore) GetDailyChart(_ context.Context, _, _ time.Time, _ string) ([]model.DailyChartPoint, error) {
	return m.chartPts, nil
}

func (m *mockStore) GetUsersWithStats(_ context.Context, _, _ time.Time, search string, limit, offset int) (model.UsersListResponse, error) {
	m.lastSearch = search
	m.lastLimit = limit
	m.lastOffset = offset

	return m.usersResp, nil
}

func (m *mockStore) GetUserDetail(_ context.Context, _ string, _, _ time.Time) (model.UserDetailResponse, error) {
	return m.userDetail, m.userErr
}

func (m *mockStore) GetAuditLogs(_ context.Context, _, _ time.Time, userID, eventType string, limit, offset int) (model.AuditLogsResponse, error) {
	m.lastAuditUser = userID
	m.lastAuditType = eventType
	m.lastLimit = limit
	m.lastOffset = offset

	return m.auditResp, nil
}

func newTestMux(store Store) *http.ServeMux {
	h := New(store)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	return mux
}

func TestHandler_GetKPI(t *testing.T) {
	store := &mockStore{
		kpiSummary: model.KPISummary{
			MinDate:     "2026-11-24",
			MaxDate:     "2026-11-30",
			TotalUsers:  100,
			ActiveUsers: 85,
			MailSent:    1250,
		},
	}

	mux := newTestMux(store)
	req := httptest.NewRequest(http.MethodGet, "/api/kpi?from=2026-11-24&to=2026-11-30", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var got model.KPISummary
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if got.ActiveUsers != 85 || got.MailSent != 1250 {
		t.Errorf("unexpected KPI summary payload: %+v", got)
	}
}

func TestHandler_GetKPI_InvalidDateReturns400(t *testing.T) {
	mux := newTestMux(&mockStore{})
	req := httptest.NewRequest(http.MethodGet, "/api/kpi?from=not-a-date", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400 for invalid date, got %d", rec.Code)
	}
}

func TestHandler_GetKPI_StoreErrorReturns500(t *testing.T) {
	store := &mockStore{kpiErr: errors.New("db connection lost")}
	mux := newTestMux(store)
	req := httptest.NewRequest(http.MethodGet, "/api/kpi", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status 500 on store error, got %d", rec.Code)
	}
}

func TestHandler_GetUsers_PaginationAndSearch(t *testing.T) {
	store := &mockStore{
		usersResp: model.UsersListResponse{
			Total: 1,
			Items: []model.UserSummary{
				{UserID: "101", Nickname: "smirnov", Name: "Смирнов Алексей", MailSent: 50},
			},
		},
	}

	mux := newTestMux(store)
	req := httptest.NewRequest(http.MethodGet, "/api/users?search=smirnov&limit=999&offset=10", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if store.lastSearch != "smirnov" {
		t.Errorf("expected search 'smirnov', got %q", store.lastSearch)
	}

	if store.lastLimit != maxLimit {
		t.Errorf("expected limit clamped to %d, got %d", maxLimit, store.lastLimit)
	}

	if store.lastOffset != 10 {
		t.Errorf("expected offset 10, got %d", store.lastOffset)
	}
}

func TestHandler_GetUserStats_NotFound(t *testing.T) {
	store := &mockStore{userErr: pgx.ErrNoRows}
	mux := newTestMux(store)
	req := httptest.NewRequest(http.MethodGet, "/api/users/unknown-id/stats", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404 when user not found, got %d", rec.Code)
	}
}

func TestHandler_GetAuditLogs_Filters(t *testing.T) {
	store := &mockStore{
		auditResp: model.AuditLogsResponse{
			Total: 1,
			Items: []model.AuditLog{
				{ID: 1, UserID: "1130001", EventType: "disk:public_link_created"},
			},
		},
	}

	mux := newTestMux(store)
	req := httptest.NewRequest(http.MethodGet, "/api/audit-logs?user_id=1130001&event_type=disk", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if store.lastAuditUser != "1130001" || store.lastAuditType != "disk" {
		t.Errorf("unexpected audit filters passed: user=%q, type=%q", store.lastAuditUser, store.lastAuditType)
	}
}
