package ach

import (
	"path/filepath"
	"testing"
)

// FlattenBatches returns a new, flattened file. The file it was called on must stay
// unchanged and valid.
func TestFinding10_FlattenBatchesDoesNotCorruptOriginalFile(t *testing.T) {
	file, err := ReadFile(filepath.Join("test", "testdata", "flattenBatchesMultipleBatchHeaders.ach"))
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("test setup: %v", err)
	}
	if len(file.Batches) < 2 {
		t.Fatalf("test setup: expected several batches, got %d", len(file.Batches))
	}

	var before []int
	for _, b := range file.Batches {
		before = append(before, b.GetHeader().BatchNumber)
	}

	flattened, err := file.FlattenBatches()
	if err != nil {
		t.Fatalf("FlattenBatches: %v", err)
	}
	if flattened == nil {
		t.Fatal("FlattenBatches returned nil")
	}

	for i, b := range file.Batches {
		if got := b.GetHeader().BatchNumber; got != before[i] {
			t.Errorf("original batch %d header BatchNumber changed from %d to %d", i, before[i], got)
		}
		if h, c := b.GetHeader().BatchNumber, b.GetControl().BatchNumber; h != c {
			t.Errorf("original batch %d header BatchNumber %d does not match control BatchNumber %d", i, h, c)
		}
	}
	if err := file.Validate(); err != nil {
		t.Errorf("original file is not valid after FlattenBatches: %v", err)
	}
}
