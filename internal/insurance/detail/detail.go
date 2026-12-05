// Package detail keeps the insurance part of a cashflow movement's detail, in
// this module's own tables: a payment on a policy (ADR 024). It is the
// insurance Applier of package details.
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

// Applier is the insurance module's part of the detail of a movement.
type Applier struct{}

// Module returns the module's name.
func (Applier) Module() string { return modules.Insurance }

// Noun says what the module takes.
func (Applier) Noun() string { return "an insurance payment" }

// Check says why the detail cannot be written, or "" when it can. Policies
// have no owner, so anyone can pay one.
func (Applier) Check(tx *sql.Tx, in details.Input, d details.Detail) (string, error) {
	return checkMonth(tx, d.Insurance.PolicyID, in.Month)
}

// CheckFit refuses a move of the movement to a month outside the policy it paid.
func (Applier) CheckFit(tx *sql.Tx, in details.Input) (string, error) {
	var policyID int64
	err := tx.QueryRow(
		"SELECT policy_id FROM insurance_payments WHERE movement_sync_id = ? ORDER BY id LIMIT 1", in.SyncID,
	).Scan(&policyID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("find the insurance payment of movement %s: %w", in.SyncID, err)
	}
	return checkMonth(tx, policyID, in.Month)
}

// Apply makes what is stored match the detail.
func (Applier) Apply(tx *sql.Tx, in details.Input, d details.Detail) error {
	return applyPayment(tx, in, d.Insurance.PolicyID)
}

// Follow moves what is stored to the movement's month and amount.
func (Applier) Follow(tx *sql.Tx, in details.Input) error {
	res, err := tx.Exec(
		`UPDATE insurance_payments SET month = ?, amount_cents = ?, updated_at = CURRENT_TIMESTAMP
		 WHERE movement_sync_id = ? AND (month IS NOT ? OR amount_cents IS NOT ?)`,
		in.Month, in.AmountCents, in.SyncID, in.Month, in.AmountCents,
	)
	if err != nil {
		return fmt.Errorf("update the insurance payment of movement %s: %w", in.SyncID, err)
	}
	return details.RaiseIfChanged(tx, res, modules.Insurance)
}

// Remove deletes what is stored for the movement.
func (Applier) Remove(tx *sql.Tx, syncID string) error {
	res, err := tx.Exec("DELETE FROM insurance_payments WHERE movement_sync_id = ?", syncID)
	if err != nil {
		return fmt.Errorf("delete the insurance payment of movement %s: %w", syncID, err)
	}
	return details.RaiseIfChanged(tx, res, modules.Insurance)
}

// checkMonth says why the policy cannot take a payment in the month: it does
// not exist, or the month is before it starts or after it ends.
func checkMonth(tx *sql.Tx, policyID int64, month string) (string, error) {
	var start string
	var end sql.NullString
	err := tx.QueryRow("SELECT start_month, end_month FROM insurance_policies WHERE id = ?", policyID).Scan(&start, &end)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Sprintf("insurance policy %d does not exist", policyID), nil
	}
	if err != nil {
		return "", fmt.Errorf("find insurance policy %d: %w", policyID, err)
	}
	if month < start {
		return fmt.Sprintf("insurance policy %d starts in %s, after the movement's %s", policyID, start, month), nil
	}
	if end.Valid && month > end.String {
		return fmt.Sprintf("insurance policy %d ended in %s, before the movement's %s", policyID, end.String, month), nil
	}
	return "", nil
}

func applyPayment(tx *sql.Tx, in details.Input, policyID int64) error {
	var id, storedPolicy int64
	var month string
	var cents money.Cents
	err := tx.QueryRow(
		`SELECT id, policy_id, month, amount_cents FROM insurance_payments
		 WHERE movement_sync_id = ? ORDER BY id LIMIT 1`,
		in.SyncID,
	).Scan(&id, &storedPolicy, &month, &cents)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if _, err := tx.Exec(
			`INSERT INTO insurance_payments (policy_id, month, amount_cents, movement_sync_id)
			 VALUES (?, ?, ?, ?)`,
			policyID, in.Month, in.AmountCents, in.SyncID,
		); err != nil {
			return fmt.Errorf("insert the insurance payment of movement %s: %w", in.SyncID, err)
		}
	case err != nil:
		return fmt.Errorf("find the insurance payment of movement %s: %w", in.SyncID, err)
	case storedPolicy != policyID || month != in.Month || cents != in.AmountCents:
		if _, err := tx.Exec(
			`UPDATE insurance_payments SET policy_id = ?, month = ?, amount_cents = ?, updated_at = CURRENT_TIMESTAMP
			 WHERE id = ?`,
			policyID, in.Month, in.AmountCents, id,
		); err != nil {
			return fmt.Errorf("update the insurance payment of movement %s: %w", in.SyncID, err)
		}
	default:
		return nil
	}
	return csvstate.Raise(tx, modules.Insurance)
}
