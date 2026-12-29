package ach

import (
	"os"
	"testing"
)

// finding04MixedIATFile loads an IAT fixture and turns its first IAT batch into a mixed
// (credit and debit) batch that carries a ForeignExchangeReference.
func finding04MixedIATFile(t *testing.T) *File {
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
	b.Header.EffectiveEntryDate = "260101"
	b.Header.ForeignExchangeReferenceIndicator = 1
	b.Header.ForeignExchangeReference = "REF123"
	_ = b.Create() // rebuild batch control and trace numbers
	if err := f.Create(); err != nil {
		t.Fatalf("file create: %v", err)
	}
	return &f
}

// When a mixed IAT batch is segmented, the foreign exchange reference (required whenever
// the ForeignExchangeReferenceIndicator is set) must be carried to both segmented batches.
// createSegmentFileIATBatchHeader copies the indicator but not the reference.
func TestFinding04SegmentedIATBatchesKeepForeignExchangeReference(t *testing.T) {
	f := finding04MixedIATFile(t)
	cf, df, err := f.SegmentFile(nil)
	if err != nil {
		t.Fatalf("SegmentFile: %v", err)
	}

	matching := 0
	for _, sf := range []*File{cf, df} {
		for _, sb := range sf.IATBatches {
			if sb.Header.ForeignExchangeReference == "REF123" {
				matching++
			}
		}
	}
	if matching != 2 {
		t.Fatalf("segmented IAT batches with ForeignExchangeReference REF123 = %d, want 2", matching)
	}
}
