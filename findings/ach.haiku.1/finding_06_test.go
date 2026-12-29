package ach

import (
	"os"
	"testing"
)

// SegmentFile must not change the file it was asked to split. It currently clears the
// TraceNumber of every IAT entry it moves, so the caller's original file loses its trace
// numbers and no longer validates.
func TestFinding06SegmentFileDoesNotModifySourceIATTraceNumbers(t *testing.T) {
	f, err := os.Open("test/testdata/iat-mixedDebitCredit.ach")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	file, err := NewReader(f).Read()
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	var before []string
	for _, b := range file.IATBatches {
		for _, e := range b.Entries {
			before = append(before, e.TraceNumber)
		}
	}
	if len(before) == 0 {
		t.Fatal("fixture has no IAT entries")
	}

	if _, _, err := file.SegmentFile(NewSegmentFileConfiguration()); err != nil {
		t.Fatalf("SegmentFile: %v", err)
	}

	i := 0
	for _, b := range file.IATBatches {
		for _, e := range b.Entries {
			if e.TraceNumber != before[i] {
				t.Fatalf("source IAT entry %d TraceNumber changed from %q to %q", i, before[i], e.TraceNumber)
			}
			i++
		}
	}
}
