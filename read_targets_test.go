package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadTargetsMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope.txt")
	if _, err := readTargets(path); err == nil {
		t.Fatal("expected an error for a missing targets file")
	}
}

func TestReadTargetsEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.txt")
	if err := os.WriteFile(path, []byte("# nothing here\n\n"), 0o644); err != nil {
		t.Fatalf("write targets: %v", err)
	}
	got, err := readTargets(path)
	if err != nil {
		t.Fatalf("readTargets: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("got %d targets, want none", len(got))
	}
}
