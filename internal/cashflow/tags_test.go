package cashflow_test

import (
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tiagorocha94/household-webapp/internal/apperr"
	"github.com/tiagorocha94/household-webapp/internal/cashflow"
	"github.com/tiagorocha94/household-webapp/internal/cashflow/store"
	"github.com/tiagorocha94/household-webapp/internal/testutil"
)

func TestNormalizeTags(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{"no tags", nil, []string{}},
		{"lowercases and trims", []string{"  Holiday "}, []string{"holiday"}},
		{"makes runs of spaces one", []string{"Home   Repairs"}, []string{"home repairs"}},
		{"lowercases letters with accents", []string{"ÉPICO"}, []string{"épico"}},
		{"drops repeats whatever the case", []string{"Kids", "kids", "KIDS"}, []string{"kids"}},
		{"sorts", []string{"kids", "gift", "car"}, []string{"car", "gift", "kids"}},
		{"a tag of exactly the longest length", []string{strings.Repeat("é", cashflow.MaxTagLength)}, []string{strings.Repeat("é", cashflow.MaxTagLength)}},
	}
	for _, tt := range tests {
		got, err := cashflow.NormalizeTags(tt.in)
		if err != nil {
			t.Errorf("%s: NormalizeTags(%q) error = %v", tt.name, tt.in, err)
			continue
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: NormalizeTags(%q) = %q, want %q", tt.name, tt.in, got, tt.want)
		}
	}
}

func TestNormalizeTagsRefuses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   []string
	}{
		{"an empty tag", []string{""}},
		{"a tag of spaces", []string{"   "}},
		{"a tag that is too long", []string{strings.Repeat("a", cashflow.MaxTagLength+1)}},
		{"a tag that is too long with accents", []string{strings.Repeat("é", cashflow.MaxTagLength+1)}},
		{"a comma", []string{"a,b"}},
		{"a pipe", []string{"a|b"}},
		{"a control character", []string{"a\x00b"}},
		{"too many tags", []string{"a", "b", "c", "d"}},
	}
	for _, tt := range tests {
		got, err := cashflow.NormalizeTags(tt.in)
		if !errors.Is(err, apperr.ErrBadRequest) {
			t.Errorf("%s: NormalizeTags(%q) = %q, %v, want a bad-request error", tt.name, tt.in, got, err)
		}
	}

	// Repeats do not count towards the limit.
	if _, err := cashflow.NormalizeTags([]string{"a", "A", "b", "c"}); err != nil {
		t.Errorf("NormalizeTags(three different tags and a repeat) error = %v, want none", err)
	}
}

func TestJoinAndSplitTags(t *testing.T) {
	t.Parallel()

	if got := cashflow.JoinTags([]string{"holiday", "kids"}); got != "holiday|kids" {
		t.Errorf("JoinTags() = %q, want holiday|kids", got)
	}
	if got := cashflow.JoinTags(nil); got != "" {
		t.Errorf("JoinTags(nil) = %q, want an empty cell", got)
	}
	if got := cashflow.SplitTags("kids|holiday"); !slices.Equal(got, []string{"holiday", "kids"}) {
		t.Errorf("SplitTags(kids|holiday) = %q, want [holiday kids]", got)
	}
	for _, cell := range []string{"", "  "} {
		if got := cashflow.SplitTags(cell); got != nil {
			t.Errorf("SplitTags(%q) = %q, want nil", cell, got)
		}
	}
}

func tagList(tags ...string) *[]string { return &tags }

// storedTags returns every tag in the database as one string, such as
// "gift,holiday,kids".
func storedTags(t *testing.T, db *sql.DB) string {
	t.Helper()
	return queryString(t, db,
		`SELECT COALESCE(group_concat(tag, ','), '') FROM (SELECT tag FROM cashflow_movement_tags ORDER BY tag)`)
}

func TestUpsertSetsKeepsAndClearsTags(t *testing.T) {
	t.Parallel()

	db := testutil.NewDB(t)
	aliceID := testutil.InsertUser(t, db, "alice")
	testutil.MustExec(t, db,
		`INSERT INTO cashflow_categories (name, direction, icon, color) VALUES ('food', 'expense', 'utensils', '#E76F51')`)
	st := store.New(db)
	revision := func() string {
		return queryString(t, db, "SELECT COALESCE((SELECT revision FROM cashflow_csv_state WHERE id = 1), 0)")
	}

	m := cashflow.MovementWrite{
		SyncID: sid(1), UserID: aliceID, Category: "food", Date: "2026-03-02", AmountCents: 1250,
		Tags: tagList("holiday", "kids"),
	}
	upsert(t, st, m)
	if got := storedTags(t, db); got != "holiday,kids" {
		t.Errorf("tags after creating = %s, want holiday,kids", got)
	}
	if got := revision(); got != "1" {
		t.Errorf("revision after creating = %s, want 1", got)
	}

	// The same tags again change nothing, and do not count as a change.
	upsert(t, st, m)
	if got := revision(); got != "1" {
		t.Errorf("revision after the same tags = %s, want 1", got)
	}

	// A movement without the tags key leaves its tags alone.
	m.Tags = nil
	upsert(t, st, m)
	if got := storedTags(t, db); got != "holiday,kids" {
		t.Errorf("tags after an upsert without the key = %s, want holiday,kids", got)
	}
	if got := revision(); got != "1" {
		t.Errorf("revision after an upsert without the key = %s, want 1", got)
	}

	// Other tags replace them, and an empty list removes them.
	m.Tags = tagList("gift")
	upsert(t, st, m)
	if got := storedTags(t, db); got != "gift" {
		t.Errorf("tags after replacing = %s, want gift", got)
	}
	if got := revision(); got != "2" {
		t.Errorf("revision after replacing = %s, want 2", got)
	}
	m.Tags = tagList()
	upsert(t, st, m)
	if got := storedTags(t, db); got != "" {
		t.Errorf("tags after clearing = %s, want none", got)
	}
	if got := revision(); got != "3" {
		t.Errorf("revision after clearing = %s, want 3", got)
	}

	// The movement's tags come with the month's movements, and go with it.
	m.Tags = tagList("kids", "car")
	upsert(t, st, m)
	movements, err := st.ListMovementsByMonth("2026-03")
	if err != nil {
		t.Fatalf("ListMovementsByMonth() error = %v", err)
	}
	if len(movements) != 1 || !slices.Equal(movements[0].Tags, []string{"car", "kids"}) {
		t.Errorf("movements = %+v, want one with the tags [car kids]", movements)
	}
	err = st.Write(func(w *store.Writer) error {
		_, err := w.DeleteMovement(aliceID, sid(1))
		return err
	})
	if err != nil {
		t.Fatalf("DeleteMovement() error = %v", err)
	}
	if got := storedTags(t, db); got != "" {
		t.Errorf("tags after deleting the movement = %s, want none", got)
	}
}

func TestImportAndExportCarryTags(t *testing.T) {
	t.Parallel()

	db, dir := importedSample(t)
	runner := newRunner()
	path := filepath.Join(dir, "cashflow_movements.csv")

	// The sample file has no tags column. Add one, with a tag in capitals.
	rows := [][]string{movementsHeaderTags}
	for i, row := range sampleMovements[1:] {
		tags := ""
		switch i {
		case 0:
			tags = "Holiday|kids"
		case 1:
			tags = "gift"
		}
		rows = append(rows, append(slices.Clone(row), tags))
	}
	writeCSV(t, path, rows)
	if err := runner.Import(db, dir); err != nil {
		t.Fatalf("Import() with a tags column error = %v", err)
	}
	if got := storedTags(t, db); got != "gift,holiday,kids" {
		t.Errorf("tags after Import() = %s, want gift,holiday,kids", got)
	}

	// The export writes them in lower case and alphabetical order.
	exportDir := t.TempDir()
	if err := runner.Export(db, exportDir); err != nil {
		t.Fatalf("Export() error = %v", err)
	}
	exported := movementRows(t, exportDir)
	if len(exported) != len(rows)-1 {
		t.Fatalf("exported movements = %d, want %d", len(exported), len(rows)-1)
	}
	if exported[0][6] != "holiday|kids" || exported[1][6] != "gift" {
		t.Errorf("exported tags = %q and %q, want holiday|kids and gift", exported[0][6], exported[1][6])
	}
	for i, row := range exported[2:] {
		if row[6] != "" {
			t.Errorf("exported movement %d has tags %q, want none", i+3, row[6])
		}
	}

	// A file from before tags is still read, and it means no tags.
	writeCSV(t, path, sampleMovements)
	if err := runner.Import(db, dir); err != nil {
		t.Fatalf("Import() of a file without the column error = %v", err)
	}
	if got := storedTags(t, db); got != "" {
		t.Errorf("tags after importing a file without the column = %s, want none", got)
	}

	// More than three tags are refused, with the row.
	rows[1][6] = "a|b|c|d"
	writeCSV(t, path, rows)
	err := runner.Import(db, dir)
	if err == nil || !strings.Contains(err.Error(), "tags") {
		t.Errorf("Import() with four tags error = %v, want one about tags", err)
	}
}
