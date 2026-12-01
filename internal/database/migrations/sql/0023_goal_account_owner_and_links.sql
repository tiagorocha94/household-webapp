-- A goal account can have an owner, like a savings account: user_id is the
-- person it belongs to, and NULL means the household. Accounts that exist keep
-- no owner, so nothing changes for them.
--
-- A goal deposit can be the detail of a cashflow movement (ADR 021): the money
-- an expense of the goals role put into the account. movement_sync_id is that
-- movement's sync_id. As for the other modules it is not a foreign key on
-- purpose: the movements file is mirrored by replacing rows, and that must
-- never remove a detail. Rows added by hand have none.
ALTER TABLE goal_accounts
ADD COLUMN user_id INTEGER REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE goal_account_movements
ADD COLUMN movement_sync_id TEXT CHECK (movement_sync_id IS NULL OR LENGTH(movement_sync_id) = 36);

CREATE INDEX IF NOT EXISTS idx_goal_account_movements_movement
ON goal_account_movements (movement_sync_id) WHERE movement_sync_id IS NOT NULL;
