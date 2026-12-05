package service_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/tiagorocha94/household-webapp/internal/apperr"
	"github.com/tiagorocha94/household-webapp/internal/insurance"
	"github.com/tiagorocha94/household-webapp/internal/insurance/service"
	"github.com/tiagorocha94/household-webapp/internal/insurance/store"
	"github.com/tiagorocha94/household-webapp/internal/money"
	"github.com/tiagorocha94/household-webapp/internal/testutil"
)

func TestListPoliciesDerivesStatusAndTotals(t *testing.T) {
	t.Parallel()

	db := testutil.NewDB(t)
	old := testutil.MustExec(t, db,
		`INSERT INTO insurance_policies (name, kind, insurer, policy_number, start_month, end_month)
		 VALUES ('Aardvark home', 'home', 'Insurer', 'A-1', '2020-01', '2026-02')`)
	life := testutil.MustExec(t, db,
		`INSERT INTO insurance_policies (name, kind, insurer, policy_number, start_month, end_month, credit_name)
		 VALUES ('Mortgage life', 'life', 'Insurer', 'L-1', '2026-01', '2026-03', 'Home')`)
	testutil.MustExec(t, db,
		`INSERT INTO insurance_policies (name, kind, insurer, policy_number, start_month)
		 VALUES ('Health', 'health', 'Insurer', 'H-1', '2026-01')`)
	testutil.MustExec(t, db, `INSERT INTO insurance_payments (policy_id, month, amount_cents) VALUES (?, '2026-01', 2500)`, life)
	testutil.MustExec(t, db, `INSERT INTO insurance_payments (policy_id, month, amount_cents) VALUES (?, '2026-03', 2600)`, life)
	testutil.MustExec(t, db, `INSERT INTO insurance_payments (policy_id, month, amount_cents) VALUES (?, '2026-02', 900)`, old)

	svc := service.New(store.New(db))
	got, err := svc.ListPolicies("2026-03")
	if err != nil {
		t.Fatalf("ListPolicies() error = %v", err)
	}
	// Active first by name; the policy that ended in February comes last.
	want := []struct {
		name, status, credit string
		count                int
		total                int64
		last                 string
	}{
		{"Health", insurance.StatusActive, "", 0, 0, ""},
		{"Mortgage life", insurance.StatusActive, "Home", 2, 5100, "2026-03"},
		{"Aardvark home", insurance.StatusEnded, "", 1, 900, "2026-02"},
	}
	if len(got) != len(want) {
		t.Fatalf("ListPolicies() = %d policies, want %d", len(got), len(want))
	}
	for i, w := range want {
		g := got[i]
		if g.Name != w.name || g.Status != w.status || g.CreditName != w.credit ||
			g.PaymentCount != w.count || int64(g.TotalPaidCents) != w.total || g.LastPaymentMonth != w.last {
			t.Errorf("policy %d = %s %s credit %q count %d total %d last %q; want %+v",
				i, g.Name, g.Status, g.CreditName, g.PaymentCount, g.TotalPaidCents, g.LastPaymentMonth, w)
		}
	}

	// The end month itself is still active.
	policy, err := svc.GetPolicy(life, "2026-03")
	if err != nil || policy.Status != insurance.StatusActive {
		t.Errorf("GetPolicy(in its end month) = %+v, %v; want active", policy, err)
	}
	payments, err := svc.ListPayments(life)
	if err != nil || len(payments) != 2 || payments[0].Month != "2026-03" {
		t.Errorf("ListPayments() = %+v, %v; want two, newest first", payments, err)
	}
}

func TestMissingPolicyIsNotFound(t *testing.T) {
	t.Parallel()

	svc := service.New(store.New(testutil.NewDB(t)))
	if _, err := svc.GetPolicy(99, "2026-01"); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("GetPolicy(missing) error = %v, want not found", err)
	}
	if _, err := svc.ListPayments(99); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("ListPayments(missing) error = %v, want not found", err)
	}
}

func TestPaymentsByMonthAddsEveryPolicy(t *testing.T) {
	t.Parallel()

	db := testutil.NewDB(t)
	life := testutil.MustExec(t, db,
		`INSERT INTO insurance_policies (name, kind, insurer, policy_number, start_month)
		 VALUES ('Mortgage life', 'life', 'Insurer', 'L-1', '2026-01')`)
	car := testutil.MustExec(t, db,
		`INSERT INTO insurance_policies (name, kind, insurer, policy_number, start_month)
		 VALUES ('Car cover', 'car', 'Insurer', 'C-1', '2026-01')`)
	testutil.MustExec(t, db, `INSERT INTO insurance_payments (policy_id, month, amount_cents) VALUES (?, '2026-01', 2500)`, life)
	testutil.MustExec(t, db, `INSERT INTO insurance_payments (policy_id, month, amount_cents) VALUES (?, '2026-01', 3800)`, car)
	testutil.MustExec(t, db, `INSERT INTO insurance_payments (policy_id, month, amount_cents) VALUES (?, '2026-02', 2500)`, life)

	got, err := service.New(store.New(db)).PaymentsByMonth()
	if err != nil {
		t.Fatalf("PaymentsByMonth() error = %v", err)
	}
	want := map[string]money.Cents{"2026-01": 6300, "2026-02": 2500}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("PaymentsByMonth() = %v, want %v", got, want)
	}
}
