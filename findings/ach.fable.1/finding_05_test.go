package ach

import (
	"testing"
	"time"
)

// Reversing a Loan Account Debit (55) produces a Loan Account Credit (52).
// The batch then holds only credits and must be marked CreditsOnly (220).
func TestFinding05_ReversalOfLoanDebit(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.StandardEntryClassCode = PPD
	bh.CompanyName = "Payee Name"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = "REVERSAL"
	bh.EffectiveEntryDate = "260105"
	bh.ODFIIdentification = "12104288"

	e := NewEntryDetail()
	e.TransactionCode = LoanDebit
	e.SetRDFI("231380104")
	e.DFIAccountNumber = "12345678"
	e.Amount = 12345
	e.IndividualName = "Jane Doe"
	e.SetTraceNumber(bh.ODFIIdentification, 1)

	batch := NewBatchPPD(bh)
	batch.AddEntry(e)
	if err := batch.Create(); err != nil {
		t.Fatalf("batch create: %v", err)
	}

	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260105"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	file := NewFile()
	file.SetHeader(fh)
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("file create: %v", err)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("original file is invalid: %v", err)
	}

	when := time.Date(2026, time.January, 7, 10, 30, 0, 0, time.UTC)
	if err := file.Reversal(when); err != nil {
		t.Fatalf("Reversal: %v", err)
	}

	b := file.Batches[0]
	if got := b.GetEntries()[0].TransactionCode; got != LoanCredit {
		t.Fatalf("reversed TransactionCode = %d, want %d", got, LoanCredit)
	}
	if got := b.GetHeader().ServiceClassCode; got != CreditsOnly {
		t.Errorf("batch header ServiceClassCode = %d, want %d (credits only)", got, CreditsOnly)
	}
	if got := b.GetControl().ServiceClassCode; got != CreditsOnly {
		t.Errorf("batch control ServiceClassCode = %d, want %d (credits only)", got, CreditsOnly)
	}
	if err := file.Validate(); err != nil {
		t.Errorf("reversal file is not valid: %v", err)
	}
}
