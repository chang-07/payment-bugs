package ach

import (
	"path/filepath"
	"testing"
)

// SegmentFile splits a mixed file into a credit file and a debit file. The IAT batches in
// the segmented files must keep the effective entry date of the original batch.
func TestFinding07_SegmentFileKeepsIATEffectiveEntryDate(t *testing.T) {
	file, err := ReadFile(filepath.Join("test", "testdata", "iat-mixedDebitCredit.ach"))
	if err != nil {
		t.Fatal(err)
	}
	if len(file.IATBatches) == 0 {
		t.Fatal("test setup: expected IAT batches")
	}
	want := file.IATBatches[0].GetHeader().EffectiveEntryDate
	if want == "" {
		t.Fatal("test setup: original IAT batch has no EffectiveEntryDate")
	}

	creditFile, debitFile, err := file.SegmentFile(NewSegmentFileConfiguration())
	if err != nil {
		t.Fatalf("SegmentFile: %v", err)
	}

	var checked int
	for name, segmented := range map[string]*File{"credit": creditFile, "debit": debitFile} {
		for i := range segmented.IATBatches {
			checked++
			if got := segmented.IATBatches[i].GetHeader().EffectiveEntryDate; got != want {
				t.Errorf("%s file IAT batch %d EffectiveEntryDate = %q, want %q", name, i, got, want)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no IAT batches in the segmented files")
	}
}
