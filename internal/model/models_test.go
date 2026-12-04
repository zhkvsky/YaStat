package model

import (
	"encoding/json"
	"testing"
)

func TestYandexUserName_FullName(t *testing.T) {
	tests := []struct {
		name     string
		input    YandexUserName
		expected string
	}{
		{
			name:     "first and last name",
			input:    YandexUserName{First: "Иван", Last: "Иванов"},
			expected: "Иванов Иван",
		},
		{
			name:     "only first name",
			input:    YandexUserName{First: "Иван"},
			expected: "Иван",
		},
		{
			name:     "only last name",
			input:    YandexUserName{Last: "Иванов"},
			expected: "Иванов",
		},
		{
			name:     "empty name",
			input:    YandexUserName{},
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.input.FullName(); got != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, got)
			}
		})
	}
}

func TestYandexStatsResponse_UnmarshalNumericAndStringUserID(t *testing.T) {
	rawJSON := `{
		"items": [
			{
				"date": "2026-11-30",
				"user_id": 1130000061767594,
				"nickname": "i.ivanov",
				"name": "Иванов Иван",
				"is_admin": true,
				"is_enabled": true,
				"mail_sent_letters_count": 42,
				"telemost_conferences_total_time_minutes": 95
			},
			{
				"date": "2026-11-30",
				"user_id": "1130000061767595",
				"nickname": "e.petrova",
				"name": "Петрова Елена"
			}
		],
		"iteration_key": "next-cursor-token"
	}`

	var resp YandexStatsResponse
	if err := json.Unmarshal([]byte(rawJSON), &resp); err != nil {
		t.Fatalf("failed to unmarshal stats response: %v", err)
	}

	if resp.IterationKey != "next-cursor-token" {
		t.Errorf("expected iteration_key next-cursor-token, got %s", resp.IterationKey)
	}

	if len(resp.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(resp.Items))
	}

	if got := resp.Items[0].UserID.String(); got != "1130000061767594" {
		t.Errorf("expected numeric user_id 1130000061767594, got %s", got)
	}

	if got := resp.Items[1].UserID.String(); got != "1130000061767595" {
		t.Errorf("expected string user_id 1130000061767595, got %s", got)
	}

	if resp.Items[0].MailSentLettersCount != 42 || resp.Items[0].TelemostConferencesTotalTimeMinutes != 95 {
		t.Errorf("unexpected metrics values: %+v", resp.Items[0])
	}
}
