package service

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagorocha94/household-webapp/internal/csvdata"
	"github.com/tiagorocha94/household-webapp/internal/csvstate"
	"github.com/tiagorocha94/household-webapp/internal/details"
	"github.com/tiagorocha94/household-webapp/internal/insurance"
	insurancedetail "github.com/tiagorocha94/household-webapp/internal/insurance/detail"
	"github.com/tiagorocha94/household-webapp/internal/money"
	"github.com/tiagorocha94/household-webapp/internal/testutil"
)

var insurancePaymentsHeader = []string{"policy", "month", "amount_cents", "description", "movement"}

// newInsuranceFixture adds an insurance category and two policies: a life
// policy from 2026-01 with no end, and a car policy from 2026-01 to 2026-06.
func newInsuranceFixture(t *testing.T) (f *syncFixture, life, car int64) {
	t.Helper()
	f = newSyncFixture(t)
	testutil.MustExec(t, f.db, `INSERT INTO cashflow_categories (name, direction, icon, color, role) VALUES ('premiums', 'expense', 'shield-check', '#0EA5E9', 'insurance')`)
	life = testutil.MustExec(t, f.db, `INSERT INTO insurance_policies (name, kind, insurer, policy_number, start_month) VALUES ('Mortgage life', 'life', 'Insurer', 'L-1', '2026-01')`)
	car = testutil.MustExec(t, f.db, `INSERT INTO insurance_policies (name, kind, insurer, policy_number, start_month, end_month, credit_name) VALUES ('Car cover', 'car', 'Insurer', 'C-1', '2026-01', '2026-06', 'Car loan')`)
	f.svc.EnableDetails(details.NewRegistry(insurancedetail.Applier{}), csvstate.NewMirror(f.db, f.dir, insurance.SeedModule{}))
	return f, life, car
}

func premium(n int, date string, cents int64, d *details.Detail) SyncOperation {
	return SyncOperation{Op: OpUpsert, SyncID: sid(n), Category: "premiums", Date: date, AmountCents: money.Cents(cents), Detail: d}
}

func policyPayment(policy int64) *details.Detail {
	return &details.Detail{Insurance: &details.Insurance{PolicyID: policy}}
}

// insurancePayments returns the payments linked to a movement as
// policy|month|cents.
func (f *syncFixture) insurancePayments(t *testing.T, syncID string) []string {
	t.Helper()
	r, err := f.db.Query(
		`SELECT p.name, m.month, m.amount_cents FROM insurance_payments m
		 JOIN insurance_policies p ON p.id = m.policy_id
		 WHERE m.movement_sync_id = ? ORDER BY m.id`, syncID)
	if err != nil {
		t.Fatalf("query insurance payments: %v", err)
	}
	defer r.Close()
	var out []string
	for r.Next() {
		var name, month string
		var cents int64
		if err := r.Scan(&name, &month, &cents); err != nil {
			t.Fatalf("scan insurance payment: %v", err)
		}
		out = append(out, strings.Join([]string{name, month, fmt.Sprint(cents)}, "|"))
	}
	return out
}

func TestSyncWritesAnInsurancePaymentWithTheMovement(t *testing.T) {
	f, life, _ := newInsuranceFixture(t)

	// Policies have no owner: bob can pay the household's policy.
	f.requireOK(t, f.apply(t, f.bobID, premium(1, "2026-03-05", 2100, policyPayment(life))))

	if got, want := strings.Join(f.insurancePayments(t, sid(1)), ";"), "Mortgage life|2026-03|2100"; got != want {
		t.Errorf("payment = %q, want %q", got, want)
	}
	rows, err := csvdata.Read(filepath.Join(f.dir, "insurance_payments.csv"), insurancePaymentsHeader)
	if err != nil {
		t.Fatalf("read insurance payments file: %v", err)
	}
	if len(rows) != 1 || rows[0][0] != "Mortgage life" || rows[0][4] != sid(1) {
		t.Errorf("insurance payments file = %v, want the payment linked to %s", rows, sid(1))
	}
}

func TestSyncInsurancePaymentFollowsTheMovement(t *testing.T) {
	f, life, car := newInsuranceFixture(t)
	f.requireOK(t, f.apply(t, f.aliceID, premium(1, "2026-03-05", 2100, policyPayment(life))))

	// A change without a detail moves the payment with the movement.
	f.requireOK(t, f.apply(t, f.aliceID, premium(1, "2026-04-02", 2200, nil)))
	if got, want := strings.Join(f.insurancePayments(t, sid(1)), ";"), "Mortgage life|2026-04|2200"; got != want {
		t.Errorf("after the change, payment = %q, want %q", got, want)
	}

	// Another policy replaces the first; it does not add a second payment.
	f.requireOK(t, f.apply(t, f.aliceID, premium(1, "2026-04-02", 2200, policyPayment(car))))
	if got, want := strings.Join(f.insurancePayments(t, sid(1)), ";"), "Car cover|2026-04|2200"; got != want {
		t.Errorf("after moving it, payment = %q, want %q", got, want)
	}

	// An empty detail removes it, and the movement stays.
	f.requireOK(t, f.apply(t, f.aliceID, premium(1, "2026-04-02", 2200, &details.Detail{})))
	if got := f.insurancePayments(t, sid(1)); len(got) != 0 {
		t.Errorf("after removing it, payments = %v, want none", got)
	}
	if got := f.rows(t); len(got) != 1 {
		t.Errorf("movements = %v, want the movement kept", got)
	}
}

func TestSyncDeletingAMovementRemovesItsInsurancePayment(t *testing.T) {
	f, life, _ := newInsuranceFixture(t)
	f.requireOK(t, f.apply(t, f.aliceID, premium(1, "2026-03-05", 2100, policyPayment(life))))

	f.requireOK(t, f.apply(t, f.aliceID, SyncOperation{Op: OpDelete, SyncID: sid(1)}))

	if got := f.insurancePayments(t, sid(1)); len(got) != 0 {
		t.Errorf("payments = %v, want none after the delete", got)
	}
	rows, err := csvdata.Read(filepath.Join(f.dir, "insurance_payments.csv"), insurancePaymentsHeader)
	if err != nil {
		t.Fatalf("read insurance payments file: %v", err)
	}
	if len(rows) != 0 {
		t.Errorf("insurance payments file = %v, want no rows", rows)
	}
}

func TestSyncRefusesAnInsuranceDetail(t *testing.T) {
	f, life, car := newInsuranceFixture(t)

	tests := []struct {
		name    string
		op      SyncOperation
		wantMsg string
	}{
		{"unknown policy", premium(1, "2026-03-05", 2100, policyPayment(9999)), "does not exist"},
		{"before the policy starts", premium(2, "2025-12-05", 2100, policyPayment(life)), "starts in 2026-01"},
		{"after the policy ends", premium(3, "2026-07-05", 3800, policyPayment(car)), "ended in 2026-06"},
		{"category without the role", food4(policyPayment(life)), "has no insurance role"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := f.apply(t, f.aliceID, tt.op)
			if !strings.Contains(res[0].Rejected, tt.wantMsg) {
				t.Errorf("reason = %q, want it to contain %q", res[0].Rejected, tt.wantMsg)
			}
		})
	}
	if got := f.rows(t); len(got) != 0 {
		t.Errorf("movements = %v, want none: a refused detail refuses the movement", got)
	}
}

func TestSyncRefusesMovingAnInsurancePaymentOutOfItsPolicy(t *testing.T) {
	f, _, car := newInsuranceFixture(t)
	f.requireOK(t, f.apply(t, f.aliceID, premium(1, "2026-06-05", 3800, policyPayment(car))))

	// Without a detail the payment would follow the movement past the policy's end.
	res := f.apply(t, f.aliceID, premium(1, "2026-07-05", 3800, nil))
	if !strings.Contains(res[0].Rejected, "ended in 2026-06") {
		t.Errorf("reason = %q, want the policy's end", res[0].Rejected)
	}
	if got, want := strings.Join(f.insurancePayments(t, sid(1)), ";"), "Car cover|2026-06|3800"; got != want {
		t.Errorf("payment = %q, want it unchanged at %q", got, want)
	}
}
