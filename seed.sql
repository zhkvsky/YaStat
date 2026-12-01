-- Seed realistic demo data for local UI development (10 users, 7 days of metrics, 12 audit logs)

-- 1. Insert demo organization employees
INSERT INTO users (user_id, nickname, name, account_type, is_admin, is_manager, is_enabled)
VALUES
    ('1130000000000001', 'a.smirnov', 'Смирнов Алексей', 'domain', TRUE, TRUE, TRUE),
    ('1130000000000002', 'e.kuznetsova', 'Кузнецова Елена', 'domain', FALSE, TRUE, TRUE),
    ('1130000000000003', 'd.volkov', 'Волков Дмитрий', 'domain', FALSE, FALSE, TRUE),
    ('1130000000000004', 'm.sokolova', 'Соколова Мария', 'domain', FALSE, TRUE, TRUE),
    ('1130000000000005', 'i.popov', 'Попов Игорь', 'domain', FALSE, FALSE, TRUE),
    ('1130000000000006', 'o.morozova', 'Морозова Ольга', 'domain', FALSE, FALSE, TRUE),
    ('1130000000000007', 's.lebedev', 'Лебедев Сергей', 'domain', TRUE, FALSE, TRUE),
    ('1130000000000008', 'n.kozlova', 'Козлова Наталья', 'domain', FALSE, FALSE, TRUE),
    ('1130000000000009', 'p.novikov', 'Новиков Павел', 'portal', FALSE, FALSE, TRUE),
    ('1130000000000010', 't.fedorova', 'Фёдорова Татьяна', 'domain', FALSE, FALSE, FALSE)
ON CONFLICT (user_id) DO UPDATE SET
                                    nickname = EXCLUDED.nickname,
                                    name = EXCLUDED.name,
                                    account_type = EXCLUDED.account_type,
                                    is_admin = EXCLUDED.is_admin,
                                    is_manager = EXCLUDED.is_manager,
                                    is_enabled = EXCLUDED.is_enabled,
                                    updated_at = CURRENT_TIMESTAMP;

-- 2. Generate 7 days of daily service metrics for each demo user
INSERT INTO user_daily_stats (
    user_id, stat_date,
    mail_last_usage_date, mail_sent_letters_count, mail_received_letters_count, mail_read_letters_count, mail_replied_letters_count,
    disk_last_usage_date, disk_uploaded_files_count, disk_file_views_count, disk_downloaded_files_count,
    messenger_last_usage_date, messenger_calls_count, messenger_chats_created_count, messenger_channels_created_count,
    telemost_last_usage_date, telemost_conferences_count, telemost_conferences_created_count,
    telemost_conferences_total_time_minutes, telemost_live_streams_created_count, telemost_live_streams_count,
    telemost_conferences_average_time_minutes
)
SELECT
    u.user_id,
    d.day::DATE AS stat_date,
    d.day::DATE,
    -- Mail metrics (lower on weekends: ISODOW 6 and 7)
    CASE WHEN EXTRACT(ISODOW FROM d.day) IN (6, 7) THEN (u.idx % 4) ELSE (12 + (u.idx * 3 + EXTRACT(DAY FROM d.day)::INT) % 25) END,
    CASE WHEN EXTRACT(ISODOW FROM d.day) IN (6, 7) THEN (u.idx % 8) ELSE (25 + (u.idx * 5 + EXTRACT(DAY FROM d.day)::INT) % 40) END,
    CASE WHEN EXTRACT(ISODOW FROM d.day) IN (6, 7) THEN (u.idx % 6) ELSE (20 + (u.idx * 4 + EXTRACT(DAY FROM d.day)::INT) % 35) END,
    CASE WHEN EXTRACT(ISODOW FROM d.day) IN (6, 7) THEN (u.idx % 2) ELSE (5 + (u.idx * 2 + EXTRACT(DAY FROM d.day)::INT) % 12) END,
    -- Disk metrics
    d.day::DATE,
    CASE WHEN EXTRACT(ISODOW FROM d.day) IN (6, 7) THEN 0 ELSE (2 + (u.idx + EXTRACT(DAY FROM d.day)::INT) % 9) END,
    CASE WHEN EXTRACT(ISODOW FROM d.day) IN (6, 7) THEN 1 ELSE (8 + (u.idx * 3 + EXTRACT(DAY FROM d.day)::INT) % 20) END,
    CASE WHEN EXTRACT(ISODOW FROM d.day) IN (6, 7) THEN 0 ELSE (3 + (u.idx * 2 + EXTRACT(DAY FROM d.day)::INT) % 11) END,
    -- Messenger metrics
    d.day::DATE,
    CASE WHEN EXTRACT(ISODOW FROM d.day) IN (6, 7) THEN 0 ELSE (1 + (u.idx + EXTRACT(DAY FROM d.day)::INT) % 6) END,
    CASE WHEN EXTRACT(ISODOW FROM d.day) IN (6, 7) THEN 0 ELSE ((u.idx + EXTRACT(DAY FROM d.day)::INT) % 3) END,
    CASE WHEN u.idx % 4 = 0 AND EXTRACT(ISODOW FROM d.day) = 1 THEN 1 ELSE 0 END,
    -- Telemost metrics
    d.day::DATE,
    CASE WHEN EXTRACT(ISODOW FROM d.day) IN (6, 7) THEN 0 ELSE (1 + (u.idx + EXTRACT(DAY FROM d.day)::INT) % 5) END,
    CASE WHEN EXTRACT(ISODOW FROM d.day) IN (6, 7) THEN 0 ELSE ((u.idx + EXTRACT(DAY FROM d.day)::INT) % 3) END,
    CASE WHEN EXTRACT(ISODOW FROM d.day) IN (6, 7) THEN 0 ELSE (25 + ((u.idx * 17 + EXTRACT(DAY FROM d.day)::INT * 11) % 140)) END,
    0,
    CASE WHEN u.idx = 1 AND EXTRACT(ISODOW FROM d.day) = 3 THEN 1 ELSE 0 END,
    CASE WHEN EXTRACT(ISODOW FROM d.day) IN (6, 7) THEN 0 ELSE 30 END
FROM (
         SELECT user_id, ROW_NUMBER() OVER (ORDER BY user_id) AS idx
         FROM users
         WHERE user_id LIKE '11300000000000%'
           AND is_enabled = TRUE
     ) u
         CROSS JOIN generate_series(
                CURRENT_DATE - INTERVAL '7 days',
                CURRENT_DATE - INTERVAL '1 day',
                INTERVAL '1 day'
                    ) AS d(day)
ON CONFLICT (user_id, stat_date) DO UPDATE SET
                                               mail_sent_letters_count = EXCLUDED.mail_sent_letters_count,
                                               mail_received_letters_count = EXCLUDED.mail_received_letters_count,
                                               mail_read_letters_count = EXCLUDED.mail_read_letters_count,
                                               mail_replied_letters_count = EXCLUDED.mail_replied_letters_count,
                                               disk_uploaded_files_count = EXCLUDED.disk_uploaded_files_count,
                                               disk_file_views_count = EXCLUDED.disk_file_views_count,
                                               disk_downloaded_files_count = EXCLUDED.disk_downloaded_files_count,
                                               messenger_calls_count = EXCLUDED.messenger_calls_count,
                                               messenger_chats_created_count = EXCLUDED.messenger_chats_created_count,
                                               telemost_conferences_count = EXCLUDED.telemost_conferences_count,
                                               telemost_conferences_total_time_minutes = EXCLUDED.telemost_conferences_total_time_minutes;

-- 3. Insert demo security audit logs
DELETE FROM audit_logs WHERE user_id LIKE '11300000000000%';

INSERT INTO audit_logs (user_id, event_type, event_timestamp, details)
VALUES
    ('1130000000000001', 'disk:public_link_created', CURRENT_TIMESTAMP - INTERVAL '1 day 2 hours', '{"file": "/Reports/Q4_Financials.xlsx", "ip": "95.165.14.22", "access": "public_read"}'),
    ('1130000000000002', 'mail:message_sent_external', CURRENT_TIMESTAMP - INTERVAL '1 day 5 hours', '{"recipient": "partner@external-corp.ru", "subject": "Согласование договора", "ip": "185.12.44.10"}'),
    ('1130000000000003', 'disk:file_downloaded', CURRENT_TIMESTAMP - INTERVAL '2 days 3 hours', '{"file": "/Engineering/Architecture_v2.pdf", "size_bytes": 4829104, "ip": "95.165.14.88"}'),
    ('1130000000000004', 'mail:forward_rule_added', CURRENT_TIMESTAMP - INTERVAL '2 days 7 hours', '{"rule_name": "Backup alerts", "target": "team-lead@company.ru", "ip": "109.252.31.19"}'),
    ('1130000000000005', 'disk:file_uploaded', CURRENT_TIMESTAMP - INTERVAL '3 days 1 hour', '{"file": "/Design/Dashboard_Mockup.fig", "size_bytes": 18492011, "ip": "95.165.14.45"}'),
    ('1130000000000001', 'mail:oauth_token_issued', CURRENT_TIMESTAMP - INTERVAL '3 days 6 hours', '{"client_name": "YaStat Collector", "scopes": ["ya360_data:read_reports"], "ip": "95.165.14.22"}'),
    ('1130000000000007', 'disk:folder_shared', CURRENT_TIMESTAMP - INTERVAL '4 days 4 hours', '{"folder": "/Security/Policies", "shared_with": "all_employees", "ip": "185.12.44.99"}'),
    ('1130000000000006', 'mail:attachment_downloaded', CURRENT_TIMESTAMP - INTERVAL '5 days 2 hours', '{"filename": "Invoice_2026_11.pdf", "sender": "billing@vendor.ru", "ip": "109.252.31.77"}');