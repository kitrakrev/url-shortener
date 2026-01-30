-- URL Shortener Database Schema
-- Initial migration

CREATE TABLE IF NOT EXISTS urls (
    id BIGSERIAL PRIMARY KEY,
    short_code VARCHAR(20) UNIQUE NOT NULL,
    original_url TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    access_count BIGINT DEFAULT 0,
    last_accessed_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX IF NOT EXISTS idx_urls_short_code ON urls(short_code);
CREATE INDEX IF NOT EXISTS idx_urls_created_at ON urls(created_at);
CREATE INDEX IF NOT EXISTS idx_urls_access_count ON urls(access_count);

-- Metrics table for tracking usage
CREATE TABLE IF NOT EXISTS url_metrics (
    id BIGSERIAL PRIMARY KEY,
    short_code VARCHAR(20) NOT NULL REFERENCES urls(short_code) ON DELETE CASCADE,
    accessed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    user_agent TEXT,
    ip_address INET,
    referrer TEXT
);

CREATE INDEX IF NOT EXISTS idx_url_metrics_short_code ON url_metrics(short_code);
CREATE INDEX IF NOT EXISTS idx_url_metrics_accessed_at ON url_metrics(accessed_at);

-- Function to increment access count
CREATE OR REPLACE FUNCTION increment_access(short_code_param VARCHAR)
RETURNS VOID AS $$
BEGIN
    UPDATE urls
    SET access_count = access_count + 1,
        last_accessed_at = NOW()
    WHERE short_code = short_code_param;
END;
$$ LANGUAGE plpgsql;

-- Function to get URL stats
CREATE OR REPLACE FUNCTION get_url_stats(short_code_param VARCHAR)
RETURNS TABLE (
    short_code VARCHAR,
    original_url TEXT,
    created_at TIMESTAMP WITH TIME ZONE,
    access_count BIGINT,
    last_accessed_at TIMESTAMP WITH TIME ZONE
) AS $$
BEGIN
    RETURN QUERY
    SELECT u.short_code, u.original_url, u.created_at, u.access_count, u.last_accessed_at
    FROM urls u
    WHERE u.short_code = short_code_param;
END;
$$ LANGUAGE plpgsql;