CREATE TABLE IF NOT EXISTS users (
    user_id VARCHAR(64) PRIMARY KEY,
    nickname VARCHAR(128) NOT NULL,
    name VARCHAR(255) NOT NULL,
    account_type VARCHAR(64),
    is_admin BOOLEAN DEFAULT FALSE,
    is_manager BOOLEAN DEFAULT FALSE,
    is_enabled BOOLEAN DEFAULT TRUE,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user_daily_stats (
    id SERIAL PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    stat_date DATE NOT NULL,

    -- mail metrics
    mail_last_usage_date DATE,
    mail_sent_letters_count INT DEFAULT 0,
    mail_received_letters_count INT DEFAULT 0,
    mail_read_letters_count INT DEFAULT 0,
    mail_replied_letters_count INT DEFAULT 0,

    -- disk metrics
    disk_last_usage_date DATE,
    disk_uploaded_files_count INT DEFAULT 0,
    disk_file_views_count INT DEFAULT 0,
    disk_downloaded_files_count INT DEFAULT 0,

    -- messenger metrics
    messenger_last_usage_date DATE,
    messenger_calls_count INT DEFAULT 0,
    messenger_chats_created_count INT DEFAULT 0,
    messenger_channels_created_count INT DEFAULT 0,

    -- telemost metrics
    telemost_last_usage_date DATE,
    telemost_conferences_count INT DEFAULT 0,
    telemost_conferences_created_count INT DEFAULT 0,
    telemost_conferences_total_time_minutes INT DEFAULT 0,
    telemost_live_streams_created_count INT DEFAULT 0,
    telemost_live_streams_count INT DEFAULT 0,
    telemost_conferences_average_time_minutes INT DEFAULT 0,

    UNIQUE (user_id, stat_date)
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id SERIAL PRIMARY KEY,
    user_id VARCHAR(64),
    event_type VARCHAR(128) NOT NULL,
    event_timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    details JSONB
);

CREATE INDEX IF NOT EXISTS idx_user_daily_stats_date ON user_daily_stats(stat_date);
CREATE INDEX IF NOT EXISTS idx_user_daily_stats_user_id ON user_daily_stats(user_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_timestamp ON audit_logs(event_timestamp);
CREATE INDEX IF NOT EXISTS idx_audit_logs_user_id ON audit_logs(user_id);