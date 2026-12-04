package yandex

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestClient_ResolveOrgID(t *testing.T) {
	client := NewClient("secret-token")

	// Case 1: Already configured
	orgID, err := client.ResolveOrgID(context.Background(), "99999")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if orgID != "99999" {
		t.Errorf("expected configured orgID 99999, got %s", orgID)
	}

	// Case 2: Fetch from Directory API
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if auth := req.Header.Get("Authorization"); auth != "OAuth secret-token" {
				t.Errorf("expected OAuth header, got %q", auth)
			}

			return jsonResponse(http.StatusOK, `{"organizations":[{"id":7442832,"name":"Test Org"}]}`), nil
		}),
	}

	orgID, err = client.ResolveOrgID(context.Background(), "")
	if err != nil {
		t.Fatalf("unexpected error fetching orgID: %v", err)
	}

	if orgID != "7442832" {
		t.Errorf("expected fetched orgID 7442832, got %s", orgID)
	}
}

func TestClient_FetchUserStatistics_Pagination(t *testing.T) {
	requestCount := 0

	client := NewClient("secret-token")
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			requestCount++
			q := req.URL.Query()

			if q.Get("start_date") != "2026-11-29" || q.Get("end_date") != "2026-11-30" {
				t.Errorf("unexpected date range query: %s", req.URL.RawQuery)
			}

			if requestCount == 1 {
				if q.Get("iteration_key") != "" {
					t.Errorf("expected empty iteration_key on first request, got %q", q.Get("iteration_key"))
				}

				return jsonResponse(http.StatusOK, `{
					"items": [{"date":"2026-11-29","user_id":101,"nickname":"u1","mail_sent_letters_count":5}],
					"iteration_key": "cursor-page-2"
				}`), nil
			}

			if q.Get("iteration_key") != "cursor-page-2" {
				t.Errorf("expected iteration_key cursor-page-2, got %q", q.Get("iteration_key"))
			}

			return jsonResponse(http.StatusOK, `{
				"items": [{"date":"2026-11-30","user_id":"102","nickname":"u2","mail_sent_letters_count":8}],
				"iteration_key": ""
			}`), nil
		}),
	}

	items, err := client.FetchUserStatistics(context.Background(), "7442832", "2026-11-29", "2026-11-30")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if requestCount != 2 {
		t.Errorf("expected 2 paginated requests, got %d", requestCount)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 total items, got %d", len(items))
	}

	if items[0].UserID.String() != "101" || items[1].UserID.String() != "102" {
		t.Errorf("unexpected item user IDs: %+v", items)
	}
}

func TestClient_FetchAuditLogs_ForbiddenError(t *testing.T) {
	client := NewClient("limited-token")
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return jsonResponse(http.StatusForbidden, `{"code":7,"message":"Forbidden"}`), nil
		}),
	}

	_, err := client.FetchAuditLogs(context.Background(), "7442832", "disk", time.Now().Add(-24*time.Hour))
	if err == nil {
		t.Fatal("expected error on 403 Forbidden response, got nil")
	}

	if !strings.Contains(err.Error(), "403") {
		t.Errorf("expected error to mention status 403, got %v", err)
	}
}
