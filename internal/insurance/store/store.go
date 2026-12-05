// Package store reads insurance policies and payments from the database.
package store

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/tiagorocha94/household-webapp/internal/insurance"
	"github.com/tiagorocha94/household-webapp/internal/money"
)

// summaryQuery selects every policy with the totals of its payments. The
// status depends on the current month, so the service derives it.
const summaryQuery = `SELECT p.id, p.name, p.kind, p.insurer, p.policy_number, p.start_month,
        COALESCE(p.end_month, ''), COALESCE(p.credit_name, ''), COALESCE(p.notes, ''),
        p.created_at, p.updated_at,
        CAST(COUNT(m.id) AS INTEGER), CAST(COALESCE(SUM(m.amount_cents), 0) AS INTEGER),
        COALESCE(MAX(m.month), '')
 FROM insurance_policies p
 LEFT JOIN insurance_payments m ON m.policy_id = p.id`

// Store provides insurance policy and payment persistence.
type Store struct {
	db *sql.DB
}

type rowScanner interface {
	Scan(dest ...any) error
}

// New creates a Store backed by the given database connection.
func New(db *sql.DB) *Store {
	return &Store{db: db}
}

// ListPolicySummaries returns every policy with its totals, ordered by name.
func (s *Store) ListPolicySummaries() ([]insurance.PolicySummary, error) {
	rows, err := s.db.Query(summaryQuery + ` GROUP BY p.id ORDER BY p.name ASC`)
	if err != nil {
		return nil, fmt.Errorf("list insurance policies: %w", err)
	}
	defer rows.Close()

	var summaries []insurance.PolicySummary
	for rows.Next() {
		var summary insurance.PolicySummary
		if err := scanSummary(rows, &summary); err != nil {
			return nil, err
		}
		summaries = append(summaries, summary)
	}
	return summaries, rows.Err()
}

// GetPolicySummaryByID returns one policy with its totals, or nil when it
// does not exist.
func (s *Store) GetPolicySummaryByID(id int64) (*insurance.PolicySummary, error) {
	row := s.db.QueryRow(summaryQuery+` WHERE p.id = ? GROUP BY p.id`, id)
	var summary insurance.PolicySummary
	if err := scanSummary(row, &summary); errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return &summary, nil
}

// ListPaymentsByPolicyID returns the payments of a policy, newest first.
func (s *Store) ListPaymentsByPolicyID(policyID int64) ([]insurance.Payment, error) {
	rows, err := s.db.Query(
		`SELECT id, policy_id, month, amount_cents, COALESCE(description, ''), created_at, updated_at
		 FROM insurance_payments WHERE policy_id = ?
		 ORDER BY month DESC, id DESC`,
		policyID,
	)
	if err != nil {
		return nil, fmt.Errorf("list payments for insurance policy %d: %w", policyID, err)
	}
	defer rows.Close()

	var payments []insurance.Payment
	for rows.Next() {
		var p insurance.Payment
		if err := rows.Scan(&p.ID, &p.PolicyID, &p.Month, &p.AmountCents, &p.Description, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan insurance payment: %w", err)
		}
		payments = append(payments, p)
	}
	return payments, rows.Err()
}

func scanSummary(row rowScanner, summary *insurance.PolicySummary) error {
	err := row.Scan(
		&summary.ID, &summary.Name, &summary.Kind, &summary.Insurer, &summary.PolicyNumber,
		&summary.StartMonth, &summary.EndMonth, &summary.CreditName, &summary.Notes,
		&summary.CreatedAt, &summary.UpdatedAt,
		&summary.PaymentCount, &summary.TotalPaidCents, &summary.LastPaymentMonth,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err != nil {
		return fmt.Errorf("scan insurance policy summary: %w", err)
	}
	return nil
}

// PaymentsByMonth returns what the payments of every policy add up to in each
// month, keyed by YYYY-MM.
func (s *Store) PaymentsByMonth() (map[string]money.Cents, error) {
	rows, err := s.db.Query(`SELECT month, SUM(amount_cents) FROM insurance_payments GROUP BY month`)
	if err != nil {
		return nil, fmt.Errorf("sum insurance payments by month: %w", err)
	}
	defer rows.Close()

	totals := make(map[string]money.Cents)
	for rows.Next() {
		var month string
		var total money.Cents
		if err := rows.Scan(&month, &total); err != nil {
			return nil, fmt.Errorf("scan insurance payment total: %w", err)
		}
		totals[month] = total
	}
	return totals, rows.Err()
}
