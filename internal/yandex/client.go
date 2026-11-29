// Package yandex implements an HTTP client for interacting with Yandex 360 APIs.
package yandex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"yastat/internal/model"
)

const (
	directoryBaseURL  = "https://api360.yandex.net/directory/v1"
	securityBaseURL   = "https://api360.yandex.net/security/v1"
	statisticsBaseURL = "https://cloud-api.yandex.net/v1/directory"
	defaultPageSize   = "100"
	statsPageSize     = "1000"
	maxAuditPages     = 10
)

// Client communicates with Yandex 360 REST APIs.
type Client struct {
	httpClient *http.Client
	token      string
}

// NewClient creates a new Yandex 360 API client with the given OAuth token.
func NewClient(token string) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		token: token,
	}
}

// ResolveOrgID returns the configured organization ID or fetches the first available one from Yandex 360.
func (c *Client) ResolveOrgID(ctx context.Context, configuredOrgID string) (string, error) {
	if configuredOrgID != "" {
		return configuredOrgID, nil
	}

	var resp model.YandexOrgsResponse
	if err := c.doGet(ctx, directoryBaseURL+"/org", &resp); err != nil {
		return "", fmt.Errorf("fetch organizations: %w", err)
	}

	if len(resp.Organizations) == 0 {
		return "", errors.New("no organizations found for provided token")
	}

	return strconv.FormatInt(resp.Organizations[0].ID, 10), nil
}

// FetchUsers retrieves all organization users across all pages.
func (c *Client) FetchUsers(ctx context.Context, orgID string) ([]model.YandexDirectoryUser, error) {
	var allUsers []model.YandexDirectoryUser

	page := 1

	for {
		endpoint := fmt.Sprintf("%s/org/%s/users?page=%d&perPage=%s", directoryBaseURL, orgID, page, defaultPageSize)

		var resp model.YandexUsersResponse
		if err := c.doGet(ctx, endpoint, &resp); err != nil {
			return nil, fmt.Errorf("fetch users page %d: %w", page, err)
		}

		allUsers = append(allUsers, resp.Users...)

		if page >= resp.Pages || len(resp.Users) == 0 {
			break
		}

		page++
	}

	return allUsers, nil
}

// FetchUserStatistics retrieves daily service usage statistics for the given date range (YYYY-MM-DD).
func (c *Client) FetchUserStatistics(ctx context.Context, orgID, startDate, endDate string) ([]model.YandexStatItem, error) {
	var (
		allItems     []model.YandexStatItem
		iterationKey string
	)

	baseEndpoint := fmt.Sprintf("%s/organizations/%s/users/statistics", statisticsBaseURL, orgID)
	page := 1

	for {
		parsedURL, err := url.Parse(baseEndpoint)
		if err != nil {
			return nil, fmt.Errorf("parse statistics url: %w", err)
		}

		query := parsedURL.Query()
		query.Set("start_date", startDate)
		query.Set("end_date", endDate)
		query.Set("limit", statsPageSize)

		if iterationKey != "" {
			query.Set("iteration_key", iterationKey)
		}

		parsedURL.RawQuery = query.Encode()

		var pageResp model.YandexStatsResponse
		if err := c.doGet(ctx, parsedURL.String(), &pageResp); err != nil {
			return nil, fmt.Errorf("fetch statistics page %d: %w", page, err)
		}

		allItems = append(allItems, pageResp.Items...)
		log.Printf("fetched statistics page %d (%d items, total %d)", page, len(pageResp.Items), len(allItems))

		if pageResp.IterationKey == "" {
			break
		}

		iterationKey = pageResp.IterationKey
		page++
	}

	return allItems, nil
}

// FetchAuditLogs retrieves security audit log events for a specific service ("disk" or "mail").
func (c *Client) FetchAuditLogs(ctx context.Context, orgID, service string, after time.Time) ([]map[string]any, error) {
	var (
		allEvents []map[string]any
		pageToken string
	)

	baseEndpoint := fmt.Sprintf("%s/org/%s/audit_log/%s", securityBaseURL, orgID, service)

	for range maxAuditPages {
		parsedURL, err := url.Parse(baseEndpoint)
		if err != nil {
			return nil, fmt.Errorf("parse audit log url: %w", err)
		}

		query := parsedURL.Query()
		query.Set("pageSize", defaultPageSize)

		if !after.IsZero() {
			query.Set("afterDate", after.UTC().Format(time.RFC3339))
		}

		if pageToken != "" {
			query.Set("pageToken", pageToken)
		}

		parsedURL.RawQuery = query.Encode()

		var resp model.YandexAuditLogResponse
		if err := c.doGet(ctx, parsedURL.String(), &resp); err != nil {
			return nil, fmt.Errorf("fetch %s audit logs: %w", service, err)
		}

		allEvents = append(allEvents, resp.Events...)

		if resp.NextPageToken == "" {
			break
		}

		pageToken = resp.NextPageToken
	}

	return allEvents, nil
}

func (c *Client) doGet(ctx context.Context, rawURL string, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "OAuth "+c.token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}

	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)

		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("decode json response: %w", err)
	}

	return nil
}
