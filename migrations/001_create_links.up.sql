CREATE TABLE links (
    code        VARCHAR(8) PRIMARY KEY,
    target_url  TEXT NOT NULL,
    click_count BIGINT NOT NULL DEFAULT 0,
    expires_at  TIMESTAMP WITH TIME ZONE,
    created_at  TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_links_expires_at ON links(expires_at) WHERE expires_at IS NOT NULL;