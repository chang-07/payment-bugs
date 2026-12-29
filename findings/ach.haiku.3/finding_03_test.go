package ach

import (
	"os"
	"testing"
)

// finding03MixedIATFile loads an IAT fixture and turns its first IAT batch into a mixed
// (credit and debit) batch, which is the only path that segments through
// createSegmentFileIATBatchHeader.
func finding03MixedIATFile(t *testing.T) *File {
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

// SegmentFile splits a mixed IAT batch into credit and debit batches. Each segmented batch
// must keep the original EffectiveEntryDate, but createSegmentFileIATBatchHeader does not
// copy it, so the segmented batches get a blank effective date.
func TestFinding03SegmentedIATBatchesKeepEffectiveEntryDate(t *testing.T) {
	f := finding03MixedIATFile(t)
	cf, df, err := f.SegmentFile(nil)
	if err != nil {
		t.Fatalf("SegmentFile: %v", err)
	}

	matching := 0
	for _, sf := range []*File{cf, df} {
		for _, sb := range sf.IATBatches {
			if sb.Header.EffectiveEntryDate == "260101" {
				matching++
			}
		}
	}
	if matching != 2 {
		t.Fatalf("segmented IAT batches with EffectiveEntryDate 260101 = %d, want 2", matching)
	}
}
