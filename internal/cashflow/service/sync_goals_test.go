package service

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tiagorocha94/household-webapp/internal/csvdata"
	"github.com/tiagorocha94/household-webapp/internal/csvstate"
	"github.com/tiagorocha94/household-webapp/internal/details"
	"github.com/tiagorocha94/household-webapp/internal/goals"
	goalsdetail "github.com/tiagorocha94/household-webapp/internal/goals/detail"
	"github.com/tiagorocha94/household-webapp/internal/money"
	"github.com/tiagorocha94/household-webapp/internal/testutil"
)

var goalMovementsHeader = []string{"account", "type", "goal", "month", "amount_cents", "description", "movement"}

// newGoalsFixture adds a goals category and three goal accounts: one of alice,
// one of bob and one of the household.
func newGoalsFixture(t *testing.T) (f *syncFixture, aliceAcc, bobAcc, houseAcc int64) {
	t.Helper()
	f = newSyncFixture(t)
	testutil.MustExec(t, f.db, `INSERT INTO cashflow_categories (name, direction, icon, color, role) VALUES ('objectives', 'expense', 'target', '#A855F7', 'goals')`)
	aliceAcc = testutil.MustExec(t, f.db, `INSERT INTO goal_accounts (name, user_id, monthly_deposit_cents) VALUES ('Alice goals', ?, 0)`, f.aliceID)
	bobAcc = testutil.MustExec(t, f.db, `INSERT INTO goal_accounts (name, user_id, monthly_deposit_cents) VALUES ('Bob goals', ?, 0)`, f.bobID)
	houseAcc = testutil.MustExec(t, f.db, `INSERT INTO goal_accounts (name, monthly_deposit_cents) VALUES ('Household goals', 0)`)
	f.svc.EnableDetails(details.NewRegistry(goalsdetail.Applier{}), csvstate.NewMirror(f.db, f.dir, goals.SeedModule{}))
	return f, aliceAcc, bobAcc, houseAcc
}

func objective(n int, date string, cents int64, d *details.Detail) SyncOperation {
	return SyncOperation{Op: OpUpsert, SyncID: sid(n), Category: "objectives", Date: date, AmountCents: money.Cents(cents), Detail: d}
}

func goalDeposit(account int64) *details.Detail {
	return &details.Detail{Goals: &details.Goals{AccountID: account}}
}

// goalDeposits returns the goal account movements linked to a movement as
// account|month|type|cents.
func (f *syncFixture) goalDeposits(t *testing.T, syncID string) []string {
	t.Helper()
	r, err := f.db.Query(
		`SELECT a.name, m.month, m.type, m.amount_cents FROM goal_account_movements m
		 JOIN goal_accounts a ON a.id = m.account_id
		 WHERE m.movement_sync_id = ? ORDER BY m.id`, syncID)
	if err != nil {
		t.Fatalf("query goal movements: %v", err)
	}
	defer r.Close()
	var out []string
	for r.Next() {
		var name, month, typ string
		var cents int64
		if err := r.Scan(&name, &month, &typ, &cents); err != nil {
			t.Fatalf("scan goal movement: %v", err)
		}
		out = append(out, strings.Join([]string{name, month, typ, fmt.Sprint(cents)}, "|"))
	}
	return out
}

func (f *syncFixture) goalsRevision(t *testing.T) int {
	t.Helper()
	var n int
	if err := f.db.QueryRow(`SELECT COALESCE((SELECT revision FROM module_csv_state WHERE module = 'goals'), 0)`).Scan(&n); err != nil {
		t.Fatalf("read goals revision: %v", err)
	}
	return n
}

func TestSyncWritesAGoalDepositWithTheMovement(t *testing.T) {
	f, aliceAcc, _, _ := newGoalsFixture(t)

	f.requireOK(t, f.apply(t, f.aliceID, objective(1, "2026-03-05", 25000, goalDeposit(aliceAcc))))

	if got, want := strings.Join(f.goalDeposits(t, sid(1)), ";"), "Alice goals|2026-03|deposit|25000"; got != want {
		t.Errorf("deposit = %q, want %q", got, want)
	}
	rows, err := csvdata.Read(filepath.Join(f.dir, "goal_account_movements.csv"), goalMovementsHeader)
	if err != nil {
		t.Fatalf("read goal movements file: %v", err)
	}
	if len(rows) != 1 || rows[0][0] != "Alice goals" || rows[0][6] != sid(1) {
		t.Errorf("goal movements file = %v, want the deposit linked to %s", rows, sid(1))
	}
}

func TestSyncGoalDepositFollowsTheMovement(t *testing.T) {
	f, aliceAcc, _, houseAcc := newGoalsFixture(t)
	f.requireOK(t, f.apply(t, f.aliceID, objective(1, "2026-03-05", 25000, goalDeposit(aliceAcc))))

	// A change without a detail moves the deposit with the movement.
	f.requireOK(t, f.apply(t, f.aliceID, objective(1, "2026-04-02", 30000, nil)))
	if got, want := strings.Join(f.goalDeposits(t, sid(1)), ";"), "Alice goals|2026-04|deposit|30000"; got != want {
		t.Errorf("after the change, deposit = %q, want %q", got, want)
	}

	// Another account replaces the first; it does not add a second deposit.
	f.requireOK(t, f.apply(t, f.aliceID, objective(1, "2026-04-02", 30000, goalDeposit(houseAcc))))
	if got, want := strings.Join(f.goalDeposits(t, sid(1)), ";"), "Household goals|2026-04|deposit|30000"; got != want {
		t.Errorf("after moving it, deposit = %q, want %q", got, want)
	}

	// An empty detail removes it, and the movement stays.
	f.requireOK(t, f.apply(t, f.aliceID, objective(1, "2026-04-02", 30000, &details.Detail{})))
	if got := f.goalDeposits(t, sid(1)); len(got) != 0 {
		t.Errorf("after removing it, deposits = %v, want none", got)
	}
	if got := f.rows(t); len(got) != 1 {
		t.Errorf("movements = %v, want the movement kept", got)
	}
}

func TestSyncDeletingAMovementRemovesItsGoalDeposit(t *testing.T) {
	f, aliceAcc, _, _ := newGoalsFixture(t)
	f.requireOK(t, f.apply(t, f.aliceID, objective(1, "2026-03-05", 25000, goalDeposit(aliceAcc))))

	f.requireOK(t, f.apply(t, f.aliceID, SyncOperation{Op: OpDelete, SyncID: sid(1)}))

	if got := f.goalDeposits(t, sid(1)); len(got) != 0 {
		t.Errorf("deposits = %v, want none after the delete", got)
	}
	rows, err := csvdata.Read(filepath.Join(f.dir, "goal_account_movements.csv"), goalMovementsHeader)
	if err != nil {
		t.Fatalf("read goal movements file: %v", err)
	}
	if len(rows) != 0 {
		t.Errorf("goal movements file = %v, want no rows", rows)
	}
}

func TestSyncGoalDepositIsIdempotent(t *testing.T) {
	f, aliceAcc, _, _ := newGoalsFixture(t)
	op := objective(1, "2026-03-05", 25000, goalDeposit(aliceAcc))
	f.requireOK(t, f.apply(t, f.aliceID, op))
	before := f.goalsRevision(t)

	f.requireOK(t, f.apply(t, f.aliceID, op))

	if after := f.goalsRevision(t); after != before {
		t.Errorf("goals revision = %d after sending again, want %d", after, before)
	}
	if got := f.goalDeposits(t, sid(1)); len(got) != 1 {
		t.Errorf("deposits = %v, want one", got)
	}
}

func TestSyncRefusesAGoalsDetail(t *testing.T) {
	f, _, bobAcc, houseAcc := newGoalsFixture(t)

	tests := []struct {
		name    string
		op      SyncOperation
		wantMsg string
	}{
		{"another person's account", objective(1, "2026-03-05", 25000, goalDeposit(bobAcc)), "belongs to another person"},
		{"unknown account", objective(2, "2026-03-05", 25000, goalDeposit(9999)), "does not exist"},
		{"category without the role", food4(goalDeposit(houseAcc)), "has no goals role"},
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

func TestSyncAHouseholdGoalAccountTakesMoneyFromAnyone(t *testing.T) {
	f, _, _, houseAcc := newGoalsFixture(t)

	f.requireOK(t, f.apply(t, f.bobID, objective(1, "2026-03-05", 25000, goalDeposit(houseAcc))))

	if got, want := strings.Join(f.goalDeposits(t, sid(1)), ";"), "Household goals|2026-03|deposit|25000"; got != want {
		t.Errorf("deposit = %q, want %q", got, want)
	}
}

func TestGoalsImportKeepsDeviceChangesWhileTheFilesAreBehind(t *testing.T) {
	f, aliceAcc, _, _ := newGoalsFixture(t)
	f.requireOK(t, f.apply(t, f.aliceID, objective(1, "2026-03-05", 25000, goalDeposit(aliceAcc))))
	// A change the files do not have yet.
	if err := csvstate.Raise(f.db, "goals"); err != nil {
		t.Fatalf("Raise() error = %v", err)
	}

	tx, err := f.db.Begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer tx.Rollback()
	files := map[string][][]string{"goal_account_movements.csv": {}}
	if err := (goals.SeedModule{}).Import(tx, files, testutil.Logger()); err != nil {
		t.Fatalf("Import() error = %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}

	if got := f.goalDeposits(t, sid(1)); len(got) != 1 {
		t.Errorf("deposits = %v, want the deposit kept: an empty file must not undo device changes", got)
	}
}
