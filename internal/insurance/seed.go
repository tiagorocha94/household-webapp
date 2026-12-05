package insurance

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/tiagorocha94/household-webapp/internal/csvdata"
	"github.com/tiagorocha94/household-webapp/internal/csvstate"
	"github.com/tiagorocha94/household-webapp/internal/database"
	"github.com/tiagorocha94/household-webapp/internal/money"
	"github.com/tiagorocha94/household-webapp/internal/month"
)

// moduleName names the module in logs, errors and the csv state.
const moduleName = "insurance"

const (
	policiesFile = "insurance_policies.csv"
	paymentsFile = "insurance_payments.csv"
)

var (
	policiesHeader = []string{"name", "kind", "insurer", "policy_number", "start_month", "end_month", "credit", "notes"}
	paymentsHeader = []string{"policy", "month", "amount_cents", "description", "movement"}
)

// SeedModule imports and exports the insurance CSV files and satisfies the
// seed package's Module interface.
type SeedModule struct{}

type policySeed struct {
	name         string
	kind         string
	insurer      string
	policyNumber string
	startMonth   string
	endMonth     string
	creditName   string
	notes        string
}

type paymentSeed struct {
	policyID    int64
	month       string
	amountCents money.Cents
	description string
	movement    string // sync_id of the cashflow movement it belongs to, or empty
}

type policyMonths struct {
	id         int64
	startMonth string
	endMonth   string
}

// Name returns the module's name for logs and errors.
func (SeedModule) Name() string { return moduleName }

// Files lists the CSV files the module imports, with their headers.
func (SeedModule) Files() []csvdata.File {
	return []csvdata.File{
		{Name: policiesFile, Header: policiesHeader},
		{Name: paymentsFile, Header: paymentsHeader},
	}
}

// Import mirrors the insurance CSV files that exist into the database.
func (SeedModule) Import(tx *sql.Tx, files map[string][][]string, log *slog.Logger) error {
	if rows, ok := files[policiesFile]; ok {
		if err := mirrorPolicies(tx, rows, log); err != nil {
			return fmt.Errorf("%s: %w", policiesFile, err)
		}
	}
	// Devices write payments. When they changed the database after the files
	// were last written, the files are older and importing them would undo
	// that; the export that follows rewrites them.
	behind, err := csvstate.Behind(tx, moduleName)
	if err != nil {
		return err
	}
	if behind {
		log.Warn("not importing insurance payments: the database has changes the files do not have yet")
		return nil
	}
	if rows, ok := files[paymentsFile]; ok {
		if err := mirrorPayments(tx, rows); err != nil {
			return fmt.Errorf("%s: %w", paymentsFile, err)
		}
	}
	return nil
}

// AfterExport records that the files now hold everything in the database. The
// seed runner calls it once they are written, at start-up, before a device can
// change anything.
func (SeedModule) AfterExport(db *sql.DB) error {
	return csvstate.MarkWritten(db, moduleName)
}

// Sync does nothing: the status of a policy is derived, not maintained.
func (SeedModule) Sync(*sql.DB, time.Time, *slog.Logger) error { return nil }

// Export returns the insurance tables in write order.
func (SeedModule) Export(db *sql.DB) ([]csvdata.Table, error) {
	steps := []struct {
		file string
		fn   func(*sql.DB) ([][]string, error)
	}{
		{policiesFile, exportPolicies},
		{paymentsFile, exportPayments},
	}
	tables := make([]csvdata.Table, 0, len(steps))
	for _, step := range steps {
		rows, err := step.fn(db)
		if err != nil {
			return nil, fmt.Errorf("export %s: %w", step.file, err)
		}
		tables = append(tables, csvdata.Table{Name: step.file, Rows: rows})
	}
	return tables, nil
}

func exportPolicies(db *sql.DB) ([][]string, error) {
	rows, err := db.Query(
		`SELECT name, kind, insurer, policy_number, start_month, COALESCE(end_month, ''),
		        COALESCE(credit_name, ''), COALESCE(notes, '')
		 FROM insurance_policies
		 ORDER BY name ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("query insurance policies for export: %w", err)
	}
	defer rows.Close()

	result := [][]string{policiesHeader}
	for rows.Next() {
		var p policySeed
		if err := rows.Scan(&p.name, &p.kind, &p.insurer, &p.policyNumber, &p.startMonth, &p.endMonth, &p.creditName, &p.notes); err != nil {
			return nil, fmt.Errorf("scan insurance policy for export: %w", err)
		}
		result = append(result, []string{p.name, p.kind, p.insurer, p.policyNumber, p.startMonth, p.endMonth, p.creditName, p.notes})
	}
	return result, rows.Err()
}

func exportPayments(db *sql.DB) ([][]string, error) {
	rows, err := db.Query(
		`SELECT p.name, m.month, m.amount_cents, COALESCE(m.description, ''), COALESCE(m.movement_sync_id, '')
		 FROM insurance_payments m
		 JOIN insurance_policies p ON p.id = m.policy_id
		 ORDER BY p.name ASC, m.month ASC, m.id ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("query insurance payments for export: %w", err)
	}
	defer rows.Close()

	result := [][]string{paymentsHeader}
	for rows.Next() {
		var policy, paymentMonth, description, movement string
		var amount money.Cents
		if err := rows.Scan(&policy, &paymentMonth, &amount, &description, &movement); err != nil {
			return nil, fmt.Errorf("scan insurance payment for export: %w", err)
		}
		result = append(result, []string{policy, paymentMonth, csvdata.FormatCents(amount), description, movement})
	}
	return result, rows.Err()
}

func validatePolicySeed(p policySeed) error {
	if p.name == "" || p.insurer == "" || p.policyNumber == "" {
		return errors.New("name, insurer and policy_number are required")
	}
	switch p.kind {
	case KindLife, KindHome, KindCar, KindHealth, KindOther:
	default:
		return fmt.Errorf("invalid kind %q: expected life, home, car, health or other", p.kind)
	}
	if err := month.Validate(p.startMonth); err != nil {
		return fmt.Errorf("invalid start_month: %w", err)
	}
	if p.endMonth != "" {
		if err := month.Validate(p.endMonth); err != nil {
			return fmt.Errorf("invalid end_month: %w", err)
		}
		if p.endMonth < p.startMonth {
			return errors.New("end_month cannot be before start_month")
		}
	}
	return nil
}

func mirrorPolicies(q database.Querier, rows [][]string, log *slog.Logger) error {
	policies := make([]policySeed, 0, len(rows))
	for i, row := range rows {
		if len(row) < len(policiesHeader) {
			return fmt.Errorf("row %d: expected %d columns", i+2, len(policiesHeader))
		}
		p := policySeed{
			name:         strings.TrimSpace(row[0]),
			kind:         strings.TrimSpace(row[1]),
			insurer:      strings.TrimSpace(row[2]),
			policyNumber: strings.TrimSpace(row[3]),
			startMonth:   strings.TrimSpace(row[4]),
			endMonth:     strings.TrimSpace(row[5]),
			creditName:   strings.TrimSpace(row[6]),
			notes:        strings.TrimSpace(row[7]),
		}
		if err := validatePolicySeed(p); err != nil {
			return fmt.Errorf("row %d: %w", i+2, err)
		}
		policies = append(policies, p)
	}

	keep := make(map[string]bool, len(policies))
	for i, p := range policies {
		if keep[p.name] {
			return fmt.Errorf("row %d: policy %q is listed more than once", i+2, p.name)
		}
		keep[p.name] = true
		// The update only fires when a column changed.
		if _, err := q.Exec(
			`INSERT INTO insurance_policies
			 (name, kind, insurer, policy_number, start_month, end_month, credit_name, notes)
			 VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''))
			 ON CONFLICT(name) DO UPDATE SET
			   kind = excluded.kind,
			   insurer = excluded.insurer,
			   policy_number = excluded.policy_number,
			   start_month = excluded.start_month,
			   end_month = excluded.end_month,
			   credit_name = excluded.credit_name,
			   notes = excluded.notes,
			   updated_at = CURRENT_TIMESTAMP
			 WHERE insurance_policies.kind IS NOT excluded.kind
			    OR insurance_policies.insurer IS NOT excluded.insurer
			    OR insurance_policies.policy_number IS NOT excluded.policy_number
			    OR insurance_policies.start_month IS NOT excluded.start_month
			    OR insurance_policies.end_month IS NOT excluded.end_month
			    OR insurance_policies.credit_name IS NOT excluded.credit_name
			    OR insurance_policies.notes IS NOT excluded.notes`,
			p.name, p.kind, p.insurer, p.policyNumber, p.startMonth, p.endMonth, p.creditName, p.notes,
		); err != nil {
			return fmt.Errorf("upsert insurance policy %q: %w", p.name, err)
		}
	}

	return csvdata.DeleteUnlisted(log, q, "insurance_policies", "SELECT id, name FROM insurance_policies", keep,
		func(r *sql.Rows) (int64, string, error) {
			var id int64
			var name string
			if err := r.Scan(&id, &name); err != nil {
				return 0, "", err
			}
			return id, name, nil
		})
}

func lookupPolicy(q database.Querier, name string) (policyMonths, error) {
	var p policyMonths
	err := q.QueryRow(
		"SELECT id, start_month, COALESCE(end_month, '') FROM insurance_policies WHERE name = ?", name,
	).Scan(&p.id, &p.startMonth, &p.endMonth)
	if errors.Is(err, sql.ErrNoRows) {
		return policyMonths{}, fmt.Errorf("policy %q not found", name)
	}
	if err != nil {
		return policyMonths{}, fmt.Errorf("find policy %q: %w", name, err)
	}
	return p, nil
}

func paymentKey(p paymentSeed) string {
	return fmt.Sprintf("%s|%d|%s|%s", p.month, p.amountCents, p.description, p.movement)
}

func mirrorPayments(q database.Querier, rows [][]string) error {
	byPolicy := make(map[int64][]paymentSeed)
	for i, row := range rows {
		if len(row) < len(paymentsHeader) {
			return fmt.Errorf("row %d: expected %d columns", i+2, len(paymentsHeader))
		}
		policy, err := lookupPolicy(q, strings.TrimSpace(row[0]))
		if err != nil {
			return fmt.Errorf("row %d: %w", i+2, err)
		}
		amount, err := csvdata.ParseNonNegativeCents(row[2], "amount_cents")
		if err != nil {
			return fmt.Errorf("row %d: %w", i+2, err)
		}
		if amount <= 0 {
			return fmt.Errorf("row %d: amount_cents must be positive", i+2)
		}
		payment := paymentSeed{
			policyID:    policy.id,
			month:       strings.TrimSpace(row[1]),
			amountCents: amount,
			description: strings.TrimSpace(row[3]),
		}
		if payment.movement, err = csvdata.ParseMovementID(row[4]); err != nil {
			return fmt.Errorf("row %d: %w", i+2, err)
		}
		if err := month.Validate(payment.month); err != nil {
			return fmt.Errorf("row %d: invalid month: %w", i+2, err)
		}
		if payment.month < policy.startMonth {
			return fmt.Errorf("row %d: payment month %s is before the policy's start_month %s", i+2, payment.month, policy.startMonth)
		}
		if policy.endMonth != "" && payment.month > policy.endMonth {
			return fmt.Errorf("row %d: payment month %s is after the policy's end_month %s", i+2, payment.month, policy.endMonth)
		}
		byPolicy[policy.id] = append(byPolicy[policy.id], payment)
	}

	// Every policy is reconciled, so policies with no rows end up with no payments.
	policyIDs, err := csvdata.QueryInt64s(q, "SELECT id FROM insurance_policies ORDER BY id")
	if err != nil {
		return fmt.Errorf("list insurance policies: %w", err)
	}
	for _, policyID := range policyIDs {
		desired := byPolicy[policyID]
		keys := make([]string, len(desired))
		for i, p := range desired {
			keys[i] = paymentKey(p)
		}
		changed, err := csvdata.ClearIfChanged(q, "insurance_payments", "policy_id", policyID,
			`SELECT month, amount_cents, COALESCE(description, ''), COALESCE(movement_sync_id, '')
			 FROM insurance_payments WHERE policy_id = ?`,
			func(r *sql.Rows) (string, error) {
				var p paymentSeed
				if err := r.Scan(&p.month, &p.amountCents, &p.description, &p.movement); err != nil {
					return "", err
				}
				return paymentKey(p), nil
			}, keys)
		if err != nil {
			return err
		}
		if !changed {
			continue
		}
		for _, p := range desired {
			if _, err := q.Exec(
				`INSERT INTO insurance_payments (policy_id, month, amount_cents, description, movement_sync_id)
				 VALUES (?, ?, ?, NULLIF(?, ''), NULLIF(?, ''))`,
				p.policyID, p.month, p.amountCents, p.description, p.movement,
			); err != nil {
				return fmt.Errorf("insert insurance payment for policy %d month %s: %w", p.policyID, p.month, err)
			}
		}
	}
	return nil
}
