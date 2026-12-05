-- Insurance policies (ADR 024): shared by the household, so they have no
-- owner. credit_name optionally names the credit that required the policy.
-- It is plain text and not a foreign key on purpose: modules do not depend on
-- each other, and the insurance module runs without the credits module.
CREATE TABLE IF NOT EXISTS insurance_policies (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE CHECK (LENGTH(TRIM(name)) > 0),
    kind TEXT NOT NULL CHECK (kind IN ('life', 'home', 'car', 'health', 'other')),
    insurer TEXT NOT NULL CHECK (LENGTH(TRIM(insurer)) > 0),
    policy_number TEXT NOT NULL CHECK (LENGTH(TRIM(policy_number)) > 0),
    start_month TEXT NOT NULL CHECK (
        start_month GLOB '2[0-1][0-9][0-9]-[0-1][0-9]'
        AND CAST(SUBSTR(start_month, 6, 2) AS INTEGER) BETWEEN 1 AND 12
    ),
    end_month TEXT CHECK (
        end_month IS NULL OR (
            end_month GLOB '2[0-1][0-9][0-9]-[0-1][0-9]'
            AND CAST(SUBSTR(end_month, 6, 2) AS INTEGER) BETWEEN 1 AND 12
        )
    ),
    credit_name TEXT CHECK (credit_name IS NULL OR LENGTH(TRIM(credit_name)) > 0),
    notes TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    CHECK (end_month IS NULL OR end_month >= start_month)
);

-- Insurance payments: premiums actually paid in a month, several per month
-- allowed. movement_sync_id is the cashflow movement that added the payment
-- from the phone (ADR 021); like the other modules it is not a foreign key, so
-- mirroring the movements file never removes a payment. Rows typed by hand
-- have none.
CREATE TABLE IF NOT EXISTS insurance_payments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    policy_id INTEGER NOT NULL REFERENCES insurance_policies(id) ON DELETE CASCADE,
    month TEXT NOT NULL CHECK (
        month GLOB '2[0-1][0-9][0-9]-[0-1][0-9]'
        AND CAST(SUBSTR(month, 6, 2) AS INTEGER) BETWEEN 1 AND 12
    ),
    amount_cents INTEGER NOT NULL CHECK (amount_cents > 0),
    description TEXT,
    movement_sync_id TEXT CHECK (movement_sync_id IS NULL OR LENGTH(movement_sync_id) = 36),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_insurance_payments_policy_month
ON insurance_payments (policy_id, month);

CREATE INDEX IF NOT EXISTS idx_insurance_payments_movement
ON insurance_payments (movement_sync_id) WHERE movement_sync_id IS NOT NULL;
