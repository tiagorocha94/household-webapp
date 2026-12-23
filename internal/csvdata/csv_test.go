package csvdata

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadOptionalAcceptsAFileWithoutTheLastColumns(t *testing.T) {
	t.Parallel()

	header := []string{"a", "b", "c"}
	write := func(rows [][]string) string {
		path := filepath.Join(t.TempDir(), "in.csv")
		if err := Write(path, rows); err != nil {
			t.Fatalf("Write() error = %v", err)
		}
		return path
	}

	full, err := ReadOptional(write([][]string{header, {"1", "2", "3"}}), header, 1)
	if err != nil || !reflect.DeepEqual(full, [][]string{{"1", "2", "3"}}) {
		t.Errorf("ReadOptional(full header) = %v, %v, want [[1 2 3]]", full, err)
	}
	short, err := ReadOptional(write([][]string{{"a", "b"}, {"1", "2"}}), header, 1)
	if err != nil || !reflect.DeepEqual(short, [][]string{{"1", "2"}}) {
		t.Errorf("ReadOptional(header without the optional column) = %v, %v, want [[1 2]]", short, err)
	}

	// A required column may not be missing, and nothing is optional for Read.
	if _, err := ReadOptional(write([][]string{{"a"}, {"1"}}), header, 1); err == nil {
		t.Error("ReadOptional(header missing a required column) error = nil, want an error")
	}
	if _, err := Read(write([][]string{{"a", "b"}, {"1", "2"}}), header); err == nil {
		t.Error("Read(header missing a column) error = nil, want an error")
	}
}

func TestWriteCSVReplacesFileWithoutLeftovers(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "out.csv")
	for _, v := range []string{"1", "2"} {
		if err := Write(path, [][]string{{"a"}, {v}}); err != nil {
			t.Fatalf("Write() error = %v", err)
		}
	}
	got, err := Read(path, []string{"a"})
	if err != nil || !reflect.DeepEqual(got, [][]string{{"2"}}) {
		t.Fatalf("Read() = %v, %v, want [[2]]", got, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("directory = %v, %v, want only out.csv", entries, err)
	}
}
