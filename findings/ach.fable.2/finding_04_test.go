package ach

import (
	"path/filepath"
	"testing"
	"time"
)

// Reversing a loan debit (55) produces a loan credit (52). The batch therefore holds
// credits and its service class code must allow credits, so the reversed file is valid.
func TestFinding04_ReversalOfLoanDebitIsCreditBatch(t *testing.T) {
	file, err := ReadFile(filepath.Join("test", "testdata", "ppd-debit.ach"))
	if err != nil {
		t.Fatal(err)
	}
	if len(file.Batches) != 1 {
		t.Fatalf("test setup: got %d batches", len(file.Batches))
	}
	for _, entry := range file.Batches[0].GetEntries() {
		entry.TransactionCode = LoanDebit
	}
	if err := file.Batches[0].Create(); err != nil {
		t.Fatalf("test setup: %v", err)
	}
	if err := file.Create(); err != nil {
		t.Fatalf("test setup: %v", err)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("test setup: loan debit file should be valid: %v", err)
	}

	if err := file.Reversal(time.Now()); err != nil {
		t.Fatalf("Reversal returned an error: %v", err)
	}

	for _, entry := range file.Batches[0].GetEntries() {
		if entry.TransactionCode != LoanCredit {
			t.Fatalf("reversed TransactionCode = %d, want %d", entry.TransactionCode, LoanCredit)
		}
	}
	if scc := file.Batches[0].GetHeader().ServiceClassCode; scc == DebitsOnly {
		t.Errorf("batch header ServiceClassCode = %d (debits only) but the batch contains only credits", scc)
	}
	if scc := file.Batches[0].GetControl().ServiceClassCode; scc == DebitsOnly {
		t.Errorf("batch control ServiceClassCode = %d (debits only) but the batch contains only credits", scc)
	}
	if err := file.Validate(); err != nil {
		t.Errorf("reversed file is not valid: %v", err)
	}
}
