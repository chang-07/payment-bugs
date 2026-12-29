package ach

import (
	"os"
	"testing"
	"time"
)

// Reversal flips each entry's transaction code. A LoanDebit (55) becomes a LoanCredit (52),
// so the batch now has credits, but the code records it as a debit. A batch that held only
// LoanDebit entries is therefore re-labelled DebitsOnly while its entries are credits.
func TestFinding10ReversalOfLoanDebitBatchIsCreditsOnly(t *testing.T) {
	f, err := os.Open("test/testdata/ppd-debit.ach")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	file, err := NewReader(f).Read()
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if len(file.Batches) == 0 {
		t.Fatal("fixture has no batches")
	}
	batch := file.Batches[0]
	if batch.GetHeader().ServiceClassCode != DebitsOnly {
		t.Fatalf("fixture service class = %d, want DebitsOnly", batch.GetHeader().ServiceClassCode)
	}
	for _, e := range batch.GetEntries() {
		e.TransactionCode = LoanDebit
	}

	if err := file.Reversal(time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("Reversal: %v", err)
	}

	got := file.Batches[0]
	for _, e := range got.GetEntries() {
		if e.TransactionCode != LoanCredit {
			t.Fatalf("reversed transaction code = %d, want %d", e.TransactionCode, LoanCredit)
		}
	}
	if sc := got.GetHeader().ServiceClassCode; sc != CreditsOnly {
		t.Fatalf("reversed batch ServiceClassCode = %d, want CreditsOnly (%d)", sc, CreditsOnly)
	}
}
