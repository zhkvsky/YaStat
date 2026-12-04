package config

import "testing"

func TestLoad_Success(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("DB_HOST", "db.local")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_USER", "tester")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_NAME", "yastat_test")
	t.Setenv("YANDEX_TOKEN", "oauth-test-token")
	t.Setenv("YANDEX_ORG_ID", "7442832")
	t.Setenv("BACKFILL_DAYS", "14")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Port != "9090" {
		t.Errorf("expected Port 9090, got %s", cfg.Port)
	}

	if cfg.YandexToken != "oauth-test-token" {
		t.Errorf("expected YandexToken oauth-test-token, got %s", cfg.YandexToken)
	}

	if cfg.YandexOrgID != "7442832" {
		t.Errorf("expected YandexOrgID 7442832, got %s", cfg.YandexOrgID)
	}

	if cfg.BackfillDays != 14 {
		t.Errorf("expected BackfillDays 14, got %d", cfg.BackfillDays)
	}

	expectedDSN := "postgres://tester:secret@db.local:5433/yastat_test?sslmode=disable"
	if got := cfg.DBDSN(); got != expectedDSN {
		t.Errorf("expected DSN %q, got %q", expectedDSN, got)
	}
}

func TestLoad_DefaultsAndInvalidInt(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")
	t.Setenv("YANDEX_TOKEN", "valid-token")
	t.Setenv("BACKFILL_DAYS", "-5")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Port != "8080" {
		t.Errorf("expected default Port 8080, got %s", cfg.Port)
	}

	if cfg.BackfillDays != defaultBackfillDays {
		t.Errorf("expected default BackfillDays %d, got %d", defaultBackfillDays, cfg.BackfillDays)
	}
}

func TestLoad_MissingToken(t *testing.T) {
	t.Setenv("YANDEX_TOKEN", "")

	cfg, err := Load()
	if err == nil {
		t.Fatal("expected error when YANDEX_TOKEN is missing, got nil")
	}

	if cfg != nil {
		t.Errorf("expected nil config on error, got %+v", cfg)
	}
}
