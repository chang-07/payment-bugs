package ach

import (
	"os"
	"testing"
)

// SegmentFile rebuilds IAT batches with createSegmentFileIATBatchHeader, which copies the
// header fields one by one but leaves out EffectiveEntryDate, so the segmented IAT batches
// lose the date on which their entries are to settle.
func TestFinding05SegmentFileKeepsIATEffectiveEntryDate(t *testing.T) {
	f, err := os.Open("test/testdata/iat-mixedDebitCredit.ach")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	file, err := NewReader(f).Read()
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if len(file.IATBatches) == 0 {
		t.Fatal("fixture has no IAT batches")
	}
	want := file.IATBatches[0].Header.EffectiveEntryDate
	if want == "" {
		t.Fatal("fixture has no effective entry date")
	}

	credit, debit, err := file.SegmentFile(NewSegmentFileConfiguration())
	if err != nil {
		t.Fatalf("SegmentFile: %v", err)
	}
	for name, out := range map[string]*File{"credit": credit, "debit": debit} {
		if out == nil || len(out.IATBatches) == 0 {
			continue
		}
		for _, b := range out.IATBatches {
			if got := b.Header.EffectiveEntryDate; got != want {
				t.Fatalf("%s file IAT batch EffectiveEntryDate = %q, want %q", name, got, want)
			}
		}
	}
	if (credit == nil || len(credit.IATBatches) == 0) && (debit == nil || len(debit.IATBatches) == 0) {
		t.Fatal("segmentation produced no IAT batches to check")
	}
}
