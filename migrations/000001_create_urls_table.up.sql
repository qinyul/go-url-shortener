CREATE TABLE IF NOT EXISTS urls (
    -- use BIGSERIAL for 64-bit auto-incrementing IDs
    id BIGSERIAL PRIMARY KEY,

    -- The original long URL
    original_url TEXT NOT NULL UNIQUE,

    -- We store the short_code for fast lookups
    short_code VARCHAR(11) UNIQUE,

    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);  