package ach

import (
	"testing"
	"time"
)

// Reversing a loan debit (55) produces a loan credit (52). The batch that
// holds only such entries must become a credits-only batch, and the reversed
// file must be valid.
func TestFinding06_ReversalOfLoanDebitUsesCreditServiceClass(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.StandardEntryClassCode = PPD
	bh.CompanyName = "ACME Corporation"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = "LOAN PMT"
	bh.ODFIIdentification = "12104288"
	bh.EffectiveEntryDate = "190816"

	ed := NewEntryDetail()
	ed.TransactionCode = LoanDebit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "123456789"
	ed.Amount = 12345
	ed.IndividualName = "Wade Arnold"
	ed.SetTraceNumber(bh.ODFIIdentification, 1)

	batch := NewBatchPPD(bh)
	batch.AddEntry(ed)
	if err := batch.Create(); err != nil {
		t.Fatalf("test setup: batch.Create: %v", err)
	}

	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "190816"
	fh.FileCreationTime = "1055"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	file := NewFile().SetHeader(fh)
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("test setup: file.Create: %v", err)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("test setup: file.Validate: %v", err)
	}

	if err := file.Reversal(time.Date(2019, time.August, 20, 10, 30, 0, 0, time.UTC)); err != nil {
		t.Fatalf("Reversal returned an error: %v", err)
	}

	entries := file.Batches[0].GetEntries()
	if len(entries) != 1 || entries[0].TransactionCode != LoanCredit {
		t.Fatalf("reversed entry has TransactionCode=%d, want %d", entries[0].TransactionCode, LoanCredit)
	}
	if got := file.Batches[0].GetHeader().ServiceClassCode; got != CreditsOnly {
		t.Errorf("batch header ServiceClassCode=%d after reversing a debit, want %d", got, CreditsOnly)
	}
	if got := file.Batches[0].GetControl().ServiceClassCode; got != CreditsOnly {
		t.Errorf("batch control ServiceClassCode=%d after reversing a debit, want %d", got, CreditsOnly)
	}
	if got := file.Batches[0].GetControl().TotalCreditEntryDollarAmount; got != 12345 {
		t.Errorf("batch control TotalCreditEntryDollarAmount=%d, want 12345", got)
	}
	if err := file.Validate(); err != nil {
		t.Errorf("reversed file is invalid: %v", err)
	}
}
