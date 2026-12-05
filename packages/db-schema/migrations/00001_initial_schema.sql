-- ENUMS for strict type safety across verticals
CREATE TYPE vertical_type AS ENUM ('sports', 'crypto', 'loans', 'forex', 'insurance');
CREATE TYPE conversion_status AS ENUM ('pending', 'cleared', 'rejected');
CREATE TYPE payout_status AS ENUM ('processing', 'success', 'failed');

-- TABLE 1: Layer 3 Sub-Affiliates
CREATE TABLE sub_affiliates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    handle VARCHAR(50) UNIQUE NOT NULL,
    paystack_recipient_code VARCHAR(100),
    revshare_tier DECIMAL(4,2) DEFAULT 0.10, -- 10% base cut
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_sub_affiliates_handle ON sub_affiliates(handle);

-- TABLE 2: Global User Identity
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_fingerprint VARCHAR(255) UNIQUE,
    phone_number VARCHAR(20), 
    total_lifetime_value_ngn DECIMAL(15,2) DEFAULT 0.00,
    last_active_at TIMESTAMPTZ DEFAULT NOW(),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- TABLE 3: High-Velocity Click Router
CREATE TABLE clicks (
    tracking_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sub_affiliate_id UUID REFERENCES sub_affiliates(id) ON DELETE SET NULL,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    vertical vertical_type NOT NULL,
    destination_provider VARCHAR(100) NOT NULL,
    ip_hash VARCHAR(255),
    user_agent TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_clicks_tracking_id ON clicks(tracking_id);
CREATE INDEX idx_clicks_user_id ON clicks(user_id);
-- Added index to quickly find clicks by sub-affiliate for dashboard metrics
CREATE INDEX idx_clicks_sub_affiliate_id ON clicks(sub_affiliate_id);

-- TABLE 4: Universal Revenue Ledger (Webhooks)
CREATE TABLE conversions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tracking_id UUID REFERENCES clicks(tracking_id) ON DELETE SET NULL,
    provider_transaction_id VARCHAR(255) UNIQUE, 
    event_type VARCHAR(50) NOT NULL, 
    gross_amount_ngn DECIMAL(15,2) NOT NULL,
    ratewise_commission_ngn DECIMAL(15,2) NOT NULL,
    sub_affiliate_commission_ngn DECIMAL(15,2) NOT NULL,
    status conversion_status DEFAULT 'pending',
    -- JSONB column allows you to store the raw webhook payload from any provider
    -- (SportyBet, FairMoney, Exness) without constantly altering the schema.
    provider_payload JSONB, 
    cleared_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_conversions_tracking_id ON conversions(tracking_id);
-- Indexing the JSONB payload allows you to query specific provider data later
CREATE INDEX idx_conversions_provider_payload ON conversions USING GIN (provider_payload);


-- Run this as a migration (e.g., 00002_add_payout_tracking.sql)
ALTER TABLE conversions ADD COLUMN payout_id UUID REFERENCES payouts(id) ON DELETE SET NULL;
CREATE INDEX idx_conversions_payout_id ON conversions(payout_id);