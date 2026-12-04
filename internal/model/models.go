// Package model defines domain entities and external API data transfer objects.
package model

import (
	"encoding/json"
	"time"
)

// User represents an organization employee stored in the database.
type User struct {
	UserID      string    `json:"user_id"`
	Nickname    string    `json:"nickname"`
	Name        string    `json:"name"`
	AccountType string    `json:"account_type"`
	IsAdmin     bool      `json:"is_admin"`
	IsManager   bool      `json:"is_manager"`
	IsEnabled   bool      `json:"is_enabled"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// UserDailyStat represents daily service usage metrics for a single user.
type UserDailyStat struct {
	ID       int64     `json:"id"`
	UserID   string    `json:"user_id"`
	StatDate time.Time `json:"stat_date"`

	MailLastUsageDate      *time.Time `json:"mail_last_usage_date,omitempty"`
	MailSentLettersCount   int        `json:"mail_sent_letters_count"`
	MailReceivedLettersCnt int        `json:"mail_received_letters_count"`
	MailReadLettersCount   int        `json:"mail_read_letters_count"`
	MailRepliedLettersCnt  int        `json:"mail_replied_letters_count"`

	DiskLastUsageDate      *time.Time `json:"disk_last_usage_date,omitempty"`
	DiskUploadedFilesCount int        `json:"disk_uploaded_files_count"`
	DiskFileViewsCount     int        `json:"disk_file_views_count"`
	DiskDownloadedFilesCnt int        `json:"disk_downloaded_files_count"`

	MessengerLastUsageDate      *time.Time `json:"messenger_last_usage_date,omitempty"`
	MessengerCallsCount         int        `json:"messenger_calls_count"`
	MessengerChatsCreatedCount  int        `json:"messenger_chats_created_count"`
	MessengerChannelsCreatedCnt int        `json:"messenger_channels_created_count"`

	TelemostLastUsageDate               *time.Time `json:"telemost_last_usage_date,omitempty"`
	TelemostConferencesCount            int        `json:"telemost_conferences_count"`
	TelemostConferencesCreatedCount     int        `json:"telemost_conferences_created_count"`
	TelemostConferencesTotalTimeMinutes int        `json:"telemost_conferences_total_time_minutes"`
	TelemostLiveStreamsCreatedCount     int        `json:"telemost_live_streams_created_count"`
	TelemostLiveStreamsCount            int        `json:"telemost_live_streams_count"`
	TelemostConferencesAvgTimeMinutes   int        `json:"telemost_conferences_average_time_minutes"`
}

// AuditLog represents a security or system audit event for a user.
type AuditLog struct {
	ID             int64          `json:"id"`
	UserID         string         `json:"user_id"`
	EventType      string         `json:"event_type"`
	EventTimestamp time.Time      `json:"event_timestamp"`
	Details        map[string]any `json:"details"`
}

// YandexOrgsResponse maps the response from the Yandex 360 organizations endpoint.
type YandexOrgsResponse struct {
	Organizations []YandexOrg `json:"organizations"`
}

// YandexOrg represents a single Yandex 360 organization.
type YandexOrg struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// YandexUsersResponse maps the paginated response from UserService_List.
type YandexUsersResponse struct {
	Users   []YandexDirectoryUser `json:"users"`
	Page    int                   `json:"page"`
	PerPage int                   `json:"perPage"`
	Pages   int                   `json:"pages"`
	Total   int                   `json:"total"`
}

// YandexDirectoryUser represents a user record from Yandex 360 Directory API.
type YandexDirectoryUser struct {
	ID        string         `json:"id"`
	Nickname  string         `json:"nickname"`
	Name      YandexUserName `json:"name"`
	IsAdmin   bool           `json:"isAdmin"`
	IsEnabled bool           `json:"isEnabled"`
}

// YandexUserName holds structured name parts of a Yandex 360 user.
type YandexUserName struct {
	First  string `json:"first"`
	Last   string `json:"last"`
	Middle string `json:"middle"`
}

// FullName formats the user's full name as "Last First".
func (n YandexUserName) FullName() string {
	if n.Last != "" && n.First != "" {
		return n.Last + " " + n.First
	}

	if n.First != "" {
		return n.First
	}

	return n.Last
}

// YandexAuditLogResponse maps the paginated response from Yandex 360 audit log API.
type YandexAuditLogResponse struct {
	Events        []map[string]any `json:"events"`
	NextPageToken string           `json:"nextPageToken"`
}

// YandexStatsResponse maps the paginated JSON response from Yandex 360 statistics API.
type YandexStatsResponse struct {
	Items        []YandexStatItem `json:"items"`
	IterationKey string           `json:"iteration_key"`
}

// YandexStatItem maps a single daily user record from Yandex 360 statistics API.
type YandexStatItem struct {
	Date                                string      `json:"date"`
	UserID                              json.Number `json:"user_id"`
	Nickname                            string      `json:"nickname"`
	AccountType                         string      `json:"account_type"`
	Name                                string      `json:"name"`
	IsAdmin                             bool        `json:"is_admin"`
	IsManager                           bool        `json:"is_manager"`
	IsEnabled                           bool        `json:"is_enabled"`
	MailLastUsageDate                   string      `json:"mail_last_usage_date"`
	MailSentLettersCount                int         `json:"mail_sent_letters_count"`
	MailReceivedLettersCount            int         `json:"mail_received_letters_count"`
	MailReadLettersCount                int         `json:"mail_read_letters_count"`
	MailRepliedLettersCount             int         `json:"mail_replied_letters_count"`
	DiskLastUsageDate                   string      `json:"disk_last_usage_date"`
	DiskUploadedFilesCount              int         `json:"disk_uploaded_files_count"`
	DiskFileViewsCount                  int         `json:"disk_file_views_count"`
	DiskDownloadedFilesCount            int         `json:"disk_downloaded_files_count"`
	MessengerLastUsageDate              string      `json:"messenger_last_usage_date"`
	MessengerCallsCount                 int         `json:"messenger_calls_count"`
	MessengerChatsCreatedCount          int         `json:"messenger_chats_created_count"`
	MessengerChannelsCreatedCount       int         `json:"messenger_channels_created_count"`
	TelemostLastUsageDate               string      `json:"telemost_last_usage_date"`
	TelemostConferencesCount            int         `json:"telemost_conferences_count"`
	TelemostConferencesCreatedCount     int         `json:"telemost_conferences_created_count"`
	TelemostConferencesTotalTimeMinutes int         `json:"telemost_conferences_total_time_minutes"`
	TelemostLiveStreamsCreatedCount     int         `json:"telemost_live_streams_created_count"`
	TelemostLiveStreamsCount            int         `json:"telemost_live_streams_count"`
	TelemostConferencesAvgTimeMinutes   int         `json:"telemost_conferences_average_time_minutes"`
}

// KPISummary holds aggregated metrics and available date bounds for the dashboard header.
type KPISummary struct {
	MinDate             string `json:"min_date"`
	MaxDate             string `json:"max_date"`
	TotalUsers          int    `json:"total_users"`
	ActiveUsers         int    `json:"active_users"`
	MailSent            int64  `json:"mail_sent"`
	MailReceived        int64  `json:"mail_received"`
	MailRead            int64  `json:"mail_read"`
	MailReplied         int64  `json:"mail_replied"`
	DiskUploaded        int64  `json:"disk_uploaded"`
	DiskDownloaded      int64  `json:"disk_downloaded"`
	DiskViews           int64  `json:"disk_views"`
	MessengerCalls      int64  `json:"messenger_calls"`
	MessengerChats      int64  `json:"messenger_chats"`
	MessengerChannels   int64  `json:"messenger_channels"`
	TelemostConferences int64  `json:"telemost_conferences"`
	TelemostCreated     int64  `json:"telemost_created"`
	TelemostMinutes     int64  `json:"telemost_minutes"`
	TelemostAvgMinutes  int64  `json:"telemost_avg_minutes"`
	TelemostStreams     int64  `json:"telemost_streams"`
}

// DailyChartPoint holds aggregated daily activity metrics across services.
type DailyChartPoint struct {
	Date                string `json:"date"`
	MailSent            int64  `json:"mail_sent"`
	MailRead            int64  `json:"mail_read"`
	DiskUploaded        int64  `json:"disk_uploaded"`
	DiskDownloaded      int64  `json:"disk_downloaded"`
	DiskViews           int64  `json:"disk_views"`
	MessengerCalls      int64  `json:"messenger_calls"`
	MessengerChats      int64  `json:"messenger_chats"`
	TelemostConferences int64  `json:"telemost_conferences"`
	TelemostMinutes     int64  `json:"telemost_minutes"`
}

// UserSummary represents a user profile combined with aggregated activity totals for a period.
type UserSummary struct {
	UserID          string `json:"user_id"`
	Nickname        string `json:"nickname"`
	Name            string `json:"name"`
	AccountType     string `json:"account_type"`
	IsAdmin         bool   `json:"is_admin"`
	IsManager       bool   `json:"is_manager"`
	IsEnabled       bool   `json:"is_enabled"`
	MailSent        int64  `json:"mail_sent"`
	MailReceived    int64  `json:"mail_received"`
	DiskActions     int64  `json:"disk_actions"`
	MessengerCalls  int64  `json:"messenger_calls"`
	MessengerChats  int64  `json:"messenger_chats"`
	TelemostCount   int64  `json:"telemost_count"`
	TelemostMinutes int64  `json:"telemost_minutes"`
}

// UsersListResponse wraps paginated user summaries with total match count.
type UsersListResponse struct {
	Items []UserSummary `json:"items"`
	Total int           `json:"total"`
}

// UserDetailResponse holds user profile metadata and daily activity rows.
type UserDetailResponse struct {
	User  User            `json:"user"`
	Stats []UserDailyStat `json:"stats"`
}

// AuditLogsResponse wraps paginated audit log events with total match count.
type AuditLogsResponse struct {
	Items []AuditLog `json:"items"`
	Total int        `json:"total"`
}
