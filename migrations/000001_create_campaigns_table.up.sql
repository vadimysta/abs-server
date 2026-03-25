CREATE TABLE IF NOT EXISTS campaigns (
    id SERIAL PRIMARY KEY,
    click_url TEXT NOT NULL,
    price NUMERIC(10, 2) NOT NULL DEFAULT 0.00,
    clicks INTEGER NOT NULL DEFAULT 0,
    target_countries TEXT[] DEFAULT '{}',
    target_browsers TEXT[] DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Index for price (to speed up auctions)
CREATE INDEX IF NOT EXISTS idx_campaigns_price ON campaigns(price DESC);
