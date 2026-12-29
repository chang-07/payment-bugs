package ach

import (
	"testing"
	"time"
)

func TestFinding01_ReversalLoanDebitSetsCreditsOnly(t *testing.T) {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260115"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.CompanyName = "My Company"
	bh.CompanyIdentification = "121042882"
	bh.StandardEntryClassCode = PPD
	bh.CompanyEntryDescription = "LOANREV"
	bh.EffectiveEntryDate = "260115"
	bh.ODFIIdentification = "12104288"

	ed := NewEntryDetail()
	ed.TransactionCode = LoanDebit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "123456789"
	ed.Amount = 10000
	ed.IndividualName = "Jane Doe"
	ed.SetTraceNumber(bh.ODFIIdentification, 1)

	batch := NewBatchPPD(bh)
	batch.AddEntry(ed)
	if err := batch.Create(); err != nil {
		t.Fatalf("batch.Create() failed: %v", err)
	}

	file := NewFile()
	file.SetHeader(fh)
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("file.Create() failed: %v", err)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("initial file.Validate() failed: %v", err)
	}

	if err := file.Reversal(time.Date(2026, 1, 16, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("file.Reversal() failed: %v", err)
	}

	gotBatch := file.Batches[0]
	if got := gotBatch.GetEntries()[0].TransactionCode; got != LoanCredit {
		t.Fatalf("expected TransactionCode %d (LoanCredit), got %d", LoanCredit, got)
	}
	if got := gotBatch.GetHeader().ServiceClassCode; got != CreditsOnly {
		t.Errorf("expected BatchHeader ServiceClassCode %d (CreditsOnly), got %d", CreditsOnly, got)
	}
	if got := gotBatch.GetControl().ServiceClassCode; got != CreditsOnly {
		t.Errorf("expected BatchControl ServiceClassCode %d (CreditsOnly), got %d", CreditsOnly, got)
	}
	if err := file.Validate(); err != nil {
		t.Errorf("reversed file should be valid, got error: %v", err)
	}
}
