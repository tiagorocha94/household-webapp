// Package detail keeps the goals part of a cashflow movement's detail, in this
// module's own tables: a deposit into a goal account. It is the goals Applier
// of package details.
package detail

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/tiagorocha94/household-webapp/internal/csvstate"
	"github.com/tiagorocha94/household-webapp/internal/details"
	"github.com/tiagorocha94/household-webapp/internal/modules"
	"github.com/tiagorocha94/household-webapp/internal/money"
)

// Applier is the goals module's part of the detail of a movement.
type Applier struct{}

// Module returns the module's name.
func (Applier) Module() string { return modules.Goals }

// Noun says what the module takes.
func (Applier) Noun() string { return "a goals detail" }

// Check says why the detail cannot be written, or "" when it can.
func (Applier) Check(tx *sql.Tx, in details.Input, d details.Detail) (string, error) {
	return checkGoals(tx, in.UserID, *d.Goals)
}

// CheckFit refuses a change of the movement that no longer fits what is stored.
// A deposit takes any amount, so nothing is refused.
func (Applier) CheckFit(*sql.Tx, details.Input) (string, error) { return "", nil }

// Apply makes what is stored match the detail.
func (Applier) Apply(tx *sql.Tx, in details.Input, d details.Detail) error {
	return applyGoals(tx, in, *d.Goals)
}

// Follow moves what is stored to the movement's month and amount.
func (Applier) Follow(tx *sql.Tx, in details.Input) error { return followGoals(tx, in) }

// Remove deletes what is stored for the movement.
func (Applier) Remove(tx *sql.Tx, syncID string) error { return removeGoals(tx, syncID) }

func checkGoals(tx *sql.Tx, userID int64, g details.Goals) (string, error) {
	var owner sql.NullInt64
	err := tx.QueryRow("SELECT user_id FROM goal_accounts WHERE id = ?", g.AccountID).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Sprintf("goal account %d does not exist", g.AccountID), nil
	}
	if err != nil {
		return "", fmt.Errorf("find goal account %d: %w", g.AccountID, err)
	}
	if owner.Valid && owner.Int64 != userID {
		return fmt.Sprintf("goal account %d belongs to another person", g.AccountID), nil
	}
	return "", nil
}

// applyGoals makes the movement's deposit match, adding it when there is none.
func applyGoals(tx *sql.Tx, in details.Input, g details.Goals) error {
	var id, accountID int64
	var month string
	var cents money.Cents
	err := tx.QueryRow(
		`SELECT id, account_id, month, amount_cents FROM goal_account_movements
		 WHERE movement_sync_id = ? ORDER BY id LIMIT 1`,
		in.SyncID,
	).Scan(&id, &accountID, &month, &cents)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if _, err := tx.Exec(
			`INSERT INTO goal_account_movements (account_id, type, amount_cents, month, movement_sync_id)
			 VALUES (?, 'deposit', ?, ?, ?)`,
			g.AccountID, in.AmountCents, in.Month, in.SyncID,
		); err != nil {
			return fmt.Errorf("insert the goal deposit of movement %s: %w", in.SyncID, err)
		}
	case err != nil:
		return fmt.Errorf("find the goal deposit of movement %s: %w", in.SyncID, err)
	case accountID != g.AccountID || month != in.Month || cents != in.AmountCents:
		if _, err := tx.Exec(
			`UPDATE goal_account_movements SET account_id = ?, month = ?, amount_cents = ? WHERE id = ?`,
			g.AccountID, in.Month, in.AmountCents, id,
		); err != nil {
			return fmt.Errorf("update the goal deposit of movement %s: %w", in.SyncID, err)
		}
	default:
		return nil
	}
	return csvstate.Raise(tx, modules.Goals)
}

// followGoals moves an existing deposit to the movement's month and amount.
func followGoals(tx *sql.Tx, in details.Input) error {
	res, err := tx.Exec(
		`UPDATE goal_account_movements SET month = ?, amount_cents = ?
		 WHERE movement_sync_id = ? AND (month IS NOT ? OR amount_cents IS NOT ?)`,
		in.Month, in.AmountCents, in.SyncID, in.Month, in.AmountCents,
	)
	if err != nil {
		return fmt.Errorf("update the goal deposit of movement %s: %w", in.SyncID, err)
	}
	return details.RaiseIfChanged(tx, res, modules.Goals)
}

func removeGoals(tx *sql.Tx, syncID string) error {
	res, err := tx.Exec("DELETE FROM goal_account_movements WHERE movement_sync_id = ?", syncID)
	if err != nil {
		return fmt.Errorf("delete the goal deposit of movement %s: %w", syncID, err)
	}
	return details.RaiseIfChanged(tx, res, modules.Goals)
}
