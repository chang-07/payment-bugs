package ach

import (
	"os"
	"testing"
)

// finding05MixedIATFile loads an IAT fixture and turns its first IAT batch into a mixed
// (credit and debit) batch with two entries that have distinct trace numbers.
func finding05MixedIATFile(t *testing.T) *File {
	t.Helper()
	fd, err := os.Open("test/testdata/20180716-IAT-A17-A18.ach")
	if err != nil {
		t.Fatal(err)
	}
	defer fd.Close()
	f, err := NewReader(fd).Read()
	if err != nil {
		t.Fatalf("reading fixture: %v", err)
	}
	b := &f.IATBatches[0]
	dup := *b.Entries[0]
	dup.TransactionCode = SavingsDebit
	dup.TraceNumber = ""
	b.Entries = append(b.Entries, &dup)
	b.Header.ServiceClassCode = MixedDebitsAndCredits
	_ = b.Create() // rebuild batch control and trace numbers
	if err := f.Create(); err != nil {
		t.Fatalf("file create: %v", err)
	}
	return &f
}

// SegmentFile must not modify the file it was given. segmentFileIATBatches clears the
// TraceNumber of each source IAT entry and then reuses those same entry pointers in the
// segmented batches, so the caller's original batch ends up with rewritten trace numbers.
func TestFinding05SegmentFileDoesNotChangeSourceIATTraceNumbers(t *testing.T) {
	f := finding05MixedIATFile(t)
	entries := f.IATBatches[0].Entries
	if len(entries) < 2 {
		t.Fatalf("expected at least 2 IAT entries, got %d", len(entries))
	}
	before := make([]string, len(entries))
	for i, e := range entries {
		before[i] = e.TraceNumber
	}

	if _, _, err := f.SegmentFile(nil); err != nil {
		t.Fatalf("SegmentFile: %v", err)
	}

	for i, e := range f.IATBatches[0].Entries {
		if e.TraceNumber != before[i] {
			t.Fatalf("source IAT entry %d TraceNumber changed from %q to %q by SegmentFile", i, before[i], e.TraceNumber)
		}
	}
}
