-- +goose NO TRANSACTION
-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS events (
    id UUID,
    created_at DateTime64(3, 'UTC'),
    app_id UUID,
    user_id String,
    session_id String,
    flow_id String,
    action LowCardinality(String),
    entity_type LowCardinality(String),
    entity_id String,
    app_version LowCardinality(String),
    app_build_number LowCardinality(String),
    utm_source LowCardinality(String),
    utm_medium LowCardinality(String),
    utm_campaign LowCardinality(String),
    utm_term LowCardinality(String),
    utm_content LowCardinality(String),
    referrer String,
    platform LowCardinality(String),
    user_agent String,
    os LowCardinality(String),
    os_version LowCardinality(String),
    ip String,
    ipv6 String,
    country LowCardinality(String),
    city LowCardinality(String),
    device_model LowCardinality(String),
    device_type LowCardinality(String),
    google_aid String,
    huawei_oaid String,
    apple_idfa String,
    apple_idfv String,
    windows_aid String,
    fallback_id String,
    mobile_operator LowCardinality(String),
    data String
) ENGINE = MergeTree()
ORDER BY (app_id, created_at, id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS events;
-- +goose StatementEnd
