// Package handler provides HTTP REST API endpoints for the YaStat dashboard.
package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"yastat/internal/model"
)

const (
	defaultLimit = 25
	maxLimit     = 200
)

// Store defines data persistence and query methods required by HTTP handlers.
type Store interface {
	GetDateBounds(ctx context.Context) (time.Time, time.Time, error)
	GetKPISummary(ctx context.Context, from, to time.Time) (model.KPISummary, error)
	GetDailyChart(ctx context.Context, from, to time.Time, userID string) ([]model.DailyChartPoint, error)
	GetUsersWithStats(ctx context.Context, from, to time.Time, search string, limit, offset int) (model.UsersListResponse, error)
	GetUserDetail(ctx context.Context, userID string, from, to time.Time) (model.UserDetailResponse, error)
	GetAuditLogs(ctx context.Context, from, to time.Time, userID, eventType string, limit, offset int) (model.AuditLogsResponse, error)
}

// Handler exposes REST API endpoints backed by a Store implementation.
type Handler struct {
	repo Store
}

// New creates a new HTTP API handler.
func New(repo Store) *Handler {
	return &Handler{repo: repo}
}

// RegisterRoutes mounts API routes and static frontend assets onto the provided ServeMux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/kpi", h.GetKPI)
	mux.HandleFunc("GET /api/charts/daily", h.GetDailyChart)
	mux.HandleFunc("GET /api/users", h.GetUsers)
	mux.HandleFunc("GET /api/users/{id}/stats", h.GetUserStats)
	mux.HandleFunc("GET /api/audit-logs", h.GetAuditLogs)
	mux.Handle("GET /", http.FileServer(http.Dir("web")))
}

// GetKPI handles GET /api/kpi requests.
func (h *Handler) GetKPI(w http.ResponseWriter, r *http.Request) {
	from, to, err := h.parseDateRange(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	summary, err := h.repo.GetKPISummary(r.Context(), from, to)
	if err != nil {
		log.Printf("GetKPI error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to load KPI summary")

		return
	}

	writeJSON(w, http.StatusOK, summary)
}

// GetDailyChart handles GET /api/charts/daily requests.
func (h *Handler) GetDailyChart(w http.ResponseWriter, r *http.Request) {
	from, to, err := h.parseDateRange(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))

	points, err := h.repo.GetDailyChart(r.Context(), from, to, userID)
	if err != nil {
		log.Printf("GetDailyChart error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to load daily chart data")

		return
	}

	writeJSON(w, http.StatusOK, points)
}

// GetUsers handles GET /api/users requests.
func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {
	from, to, err := h.parseDateRange(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	search := strings.TrimSpace(r.URL.Query().Get("search"))
	limit, offset := parsePagination(r)

	usersResp, err := h.repo.GetUsersWithStats(r.Context(), from, to, search, limit, offset)
	if err != nil {
		log.Printf("GetUsers error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to load users list")

		return
	}

	writeJSON(w, http.StatusOK, usersResp)
}

// GetUserStats handles GET /api/users/{id}/stats requests.
func (h *Handler) GetUserStats(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimSpace(r.PathValue("id"))
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user id is required")

		return
	}

	from, to, err := h.parseDateRange(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	detail, err := h.repo.GetUserDetail(r.Context(), userID, from, to)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "user not found")

			return
		}

		log.Printf("GetUserStats error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to load user stats")

		return
	}

	writeJSON(w, http.StatusOK, detail)
}

// GetAuditLogs handles GET /api/audit-logs requests.
func (h *Handler) GetAuditLogs(w http.ResponseWriter, r *http.Request) {
	from, to, err := h.parseDateRange(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())

		return
	}

	toEndOfDay := to.Add(24*time.Hour - time.Nanosecond)
	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	eventType := strings.TrimSpace(r.URL.Query().Get("event_type"))
	limit, offset := parsePagination(r)

	logsResp, err := h.repo.GetAuditLogs(r.Context(), from, toEndOfDay, userID, eventType, limit, offset)
	if err != nil {
		log.Printf("GetAuditLogs error: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to load audit logs")

		return
	}

	writeJSON(w, http.StatusOK, logsResp)
}

func (h *Handler) parseDateRange(r *http.Request) (time.Time, time.Time, error) {
	minBound, maxBound, err := h.repo.GetDateBounds(r.Context())
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	from := minBound
	to := maxBound

	if fromStr != "" {
		parsed, err := time.Parse("2006-01-02", fromStr)
		if err != nil {
			return time.Time{}, time.Time{}, errors.New("invalid 'from' date format, expected YYYY-MM-DD")
		}

		from = parsed
	}

	if toStr != "" {
		parsed, err := time.Parse("2006-01-02", toStr)
		if err != nil {
			return time.Time{}, time.Time{}, errors.New("invalid 'to' date format, expected YYYY-MM-DD")
		}

		to = parsed
	}

	return from, to, nil
}

func parsePagination(r *http.Request) (int, int) {
	limit := defaultLimit
	offset := 0

	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		if parsed, err := strconv.Atoi(rawLimit); err == nil && parsed > 0 {
			limit = min(parsed, maxLimit)
		}
	}

	if rawOffset := r.URL.Query().Get("offset"); rawOffset != "" {
		if parsed, err := strconv.Atoi(rawOffset); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	return limit, offset
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("failed to encode json response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
