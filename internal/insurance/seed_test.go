package insurance_test

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tiagorocha94/household-webapp/internal/csvdata"
	"github.com/tiagorocha94/household-webapp/internal/csvstate"
	"github.com/tiagorocha94/household-webapp/internal/insurance"
	"github.com/tiagorocha94/household-webapp/internal/seed"
	"github.com/tiagorocha94/household-webapp/internal/testutil"
)

const link = "123e4567-e89b-12d3-a456-426614174000"

var (
	policiesHeader = []string{"name", "kind", "insurer", "policy_number", "start_month", "end_month", "credit", "notes"}
	paymentsHeader = []string{"policy", "month", "amount_cents", "description", "movement"}
)

func writeCSV(t *testing.T, path string, rows [][]string) {
	t.Helper()
	if err := csvdata.Write(path, rows); err != nil {
		t.Fatalf("write test CSV %s: %v", path, err)
	}
}

func readCSV(t *testing.T, path string, header []string) [][]string {
	t.Helper()
	rows, err := csvdata.Read(path, header)
	if err != nil {
		t.Fatalf("read CSV %s: %v", path, err)
	}
	return rows
}

func TestInsuranceCSVRoundTrip(t *testing.T) {
	t.Parallel()

	db := testutil.NewDB(t)
	runner := seed.NewRunner(testutil.Logger(), insurance.SeedModule{})
	dir := t.TempDir()
	policies := [][]string{
		{"Health", "health", "Insurer B", "H-9", "2025-06", "", "", ""},
		{"Mortgage life", "life", "Insurer A", "L-1", "2026-01", "2055-12", "Home", "Required by the bank"},
	}
	payments := [][]string{
		{"Health", "2025-06", "3000", "", ""},
		{"Mortgage life", "2026-01", "2500", "January", link},
		{"Mortgage life", "2026-01", "100", "Adjustment", ""},
	}
	writeCSV(t, filepath.Join(dir, "insurance_policies.csv"), append([][]string{policiesHeader}, policies...))
	writeCSV(t, filepath.Join(dir, "insurance_payments.csv"), append([][]string{paymentsHeader}, payments...))

	if err := runner.Import(db, dir); err != nil {
		t.Fatalf("Import() error = %v", err)
	}
	var credit string
	var total int64
	if err := db.QueryRow(
		`SELECT p.credit_name, SUM(m.amount_cents) FROM insurance_policies p
		 JOIN insurance_payments m ON m.policy_id = p.id WHERE p.name = 'Mortgage life'`,
	).Scan(&credit, &total); err != nil {
		t.Fatalf("query policy: %v", err)
	}
	if credit != "Home" || total != 2600 {
		t.Errorf("Mortgage life = credit %q, total %d; want Home, 2600", credit, total)
	}

	exportDir := t.TempDir()
	if err := runner.Export(db, exportDir); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	if got := readCSV(t, filepath.Join(exportDir, "insurance_policies.csv"), policiesHeader); !reflect.DeepEqual(got, policies) {
		t.Errorf("exported policies = %#v, want %#v", got, policies)
	}
	if got := readCSV(t, filepath.Join(exportDir, "insurance_payments.csv"), paymentsHeader); !reflect.DeepEqual(got, payments) {
		t.Errorf("exported payments = %#v, want %#v", got, payments)
	}
}

func TestInsuranceImportIsIdempotentAndMirrorsCSV(t *testing.T) {
	t.Parallel()

	db := testutil.NewDB(t)
	runner := seed.NewRunner(testutil.Logger(), insurance.SeedModule{})
	dir := t.TempDir()
	writeCSV(t, filepath.Join(dir, "insurance_policies.csv"), [][]string{
		policiesHeader,
		{"Car cover", "car", "Insurer", "C-1", "2026-01", "", "Car", ""},
		{"Old home", "home", "Insurer", "O-1", "2020-01", "2025-12", "", ""},
	})
	writeCSV(t, filepath.Join(dir, "insurance_payments.csv"), [][]string{
		paymentsHeader,
		{"Car cover", "2026-01", "4500", "", ""},
		{"Old home", "2025-12", "2000", "", ""},
	})
	if err := runner.Import(db, dir); err != nil {
		t.Fatalf("Import() error = %v", err)
	}
	const oldStamp = "2000-01-01 00:00:00"
	testutil.MustExec(t, db, "UPDATE insurance_policies SET updated_at = ?", oldStamp)
	ids := func() string {
		var s string
		if err := db.QueryRow("SELECT group_concat(id) FROM (SELECT id FROM insurance_payments ORDER BY id)").Scan(&s); err != nil {
			t.Fatalf("query payment ids: %v", err)
		}
		return s
	}
	before := ids()

	if err := runner.Import(db, dir); err != nil {
		t.Fatalf("second Import() error = %v", err)
	}
	if got := ids(); got != before {
		t.Errorf("payment ids = %s, want %s: an unchanged file must not rewrite rows", got, before)
	}
	var untouched int
	if err := db.QueryRow("SELECT COUNT(*) FROM insurance_policies WHERE CAST(updated_at AS TEXT) = ?", oldStamp).Scan(&untouched); err != nil || untouched != 2 {
		t.Errorf("untouched policies = %d, %v; want 2", untouched, err)
	}

	// Dropping a policy from the file removes it with its payments.
	writeCSV(t, filepath.Join(dir, "insurance_policies.csv"), [][]string{
		policiesHeader,
		{"Car cover", "car", "Insurer", "C-1", "2026-01", "", "Car", ""},
	})
	writeCSV(t, filepath.Join(dir, "insurance_payments.csv"), [][]string{
		paymentsHeader,
		{"Car cover", "2026-01", "4500", "", ""},
	})
	if err := runner.Import(db, dir); err != nil {
		t.Fatalf("Import(without Old home) error = %v", err)
	}
	var policies, payments int
	if err := db.QueryRow("SELECT (SELECT COUNT(*) FROM insurance_policies), (SELECT COUNT(*) FROM insurance_payments)").Scan(&policies, &payments); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if policies != 1 || payments != 1 {
		t.Errorf("policies, payments = %d, %d; want 1, 1", policies, payments)
	}
}

func TestInsuranceImportRejectsBadRows(t *testing.T) {
	t.Parallel()

	good := []string{"Car cover", "car", "Insurer", "C-1", "2026-01", "2026-12", "", ""}
	tests := []struct {
		name     string
		policies [][]string
		payments [][]string
		want     string
	}{
		{"unknown kind", [][]string{{"Car cover", "pet", "Insurer", "C-1", "2026-01", "", "", ""}}, nil, "invalid kind"},
		{"missing insurer", [][]string{{"Car cover", "car", "", "C-1", "2026-01", "", "", ""}}, nil, "required"},
		{"bad start month", [][]string{{"Car cover", "car", "Insurer", "C-1", "2026-13", "", "", ""}}, nil, "start_month"},
		{"end before start", [][]string{{"Car cover", "car", "Insurer", "C-1", "2026-05", "2026-04", "", ""}}, nil, "end_month"},
		{"repeated name", [][]string{good, good}, nil, "more than once"},
		{"unknown policy", [][]string{good}, [][]string{{"Other", "2026-01", "100", "", ""}}, "not found"},
		{"zero amount", [][]string{good}, [][]string{{"Car cover", "2026-01", "0", "", ""}}, "positive"},
		{"negative amount", [][]string{good}, [][]string{{"Car cover", "2026-01", "-5", "", ""}}, "amount_cents"},
		{"before start", [][]string{good}, [][]string{{"Car cover", "2025-12", "100", "", ""}}, "before the policy's start_month"},
		{"after end", [][]string{good}, [][]string{{"Car cover", "2027-01", "100", "", ""}}, "after the policy's end_month"},
		{"bad movement", [][]string{good}, [][]string{{"Car cover", "2026-01", "100", "", "not-a-sync-id"}}, "row 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			db := testutil.NewDB(t)
			runner := seed.NewRunner(testutil.Logger(), insurance.SeedModule{})
			dir := t.TempDir()
			writeCSV(t, filepath.Join(dir, "insurance_policies.csv"), append([][]string{policiesHeader}, tt.policies...))
			writeCSV(t, filepath.Join(dir, "insurance_payments.csv"), append([][]string{paymentsHeader}, tt.payments...))
			err := runner.Import(db, dir)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Import() error = %v, want one containing %q", err, tt.want)
			}
		})
	}
}

// A phone changed payments after the files were written: importing the older
// payments file would undo that, so it is skipped until the files are rewritten.
func TestInsuranceImportSkipsPaymentsWhenTheFilesAreBehind(t *testing.T) {
	t.Parallel()

	db := testutil.NewDB(t)
	runner := seed.NewRunner(testutil.Logger(), insurance.SeedModule{})
	dir := t.TempDir()
	writeCSV(t, filepath.Join(dir, "insurance_policies.csv"), [][]string{
		policiesHeader,
		{"Car cover", "car", "Insurer", "C-1", "2026-01", "", "", ""},
	})
	writeCSV(t, filepath.Join(dir, "insurance_payments.csv"), [][]string{paymentsHeader})
	if err := runner.Import(db, dir); err != nil {
		t.Fatalf("Import() error = %v", err)
	}
	testutil.MustExec(t, db,
		`INSERT INTO insurance_payments (policy_id, month, amount_cents, movement_sync_id)
		 SELECT id, '2026-02', 4500, ? FROM insurance_policies`, link)
	if err := csvstate.Raise(db, "insurance"); err != nil {
		t.Fatalf("Raise() error = %v", err)
	}

	if err := runner.Import(db, dir); err != nil {
		t.Fatalf("Import(behind) error = %v", err)
	}
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM insurance_payments").Scan(&count); err != nil || count != 1 {
		t.Errorf("payments = %d, %v; want the phone's payment kept", count, err)
	}
}
