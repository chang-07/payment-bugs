package ach

import (
	"testing"
	"time"
)

// Reversing a loan debit (55) produces a loan credit (52), so the reversal batch is credits only.
func TestFinding05_ReversalLoanDebitServiceClass(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.CompanyName = "Name"
	bh.CompanyIdentification = "121042882"
	bh.StandardEntryClassCode = PPD
	bh.CompanyEntryDescription = "PAYMENT"
	bh.EffectiveEntryDate = "300102"
	bh.ODFIIdentification = "12104288"

	ed := NewEntryDetail()
	ed.TransactionCode = LoanDebit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "12345678"
	ed.Amount = 5000
	ed.IndividualName = "Jane Doe"
	ed.SetTraceNumber(bh.ODFIIdentification, 1)

	batch := NewBatchPPD(bh)
	batch.AddEntry(ed)
	if err := batch.Create(); err != nil {
		t.Fatal(err)
	}

	fh := NewFileHeader()
	fh.ImmediateOrigin = "121042882"
	fh.ImmediateDestination = "231380104"
	fh.FileCreationDate = "300101"
	fh.FileCreationTime = "1200"
	file := NewFile().SetHeader(fh)
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatal(err)
	}

	if err := file.Reversal(time.Date(2030, 1, 2, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}

	got := file.Batches[0].GetEntries()[0].TransactionCode
	if got != LoanCredit {
		t.Fatalf("TransactionCode = %d, want %d", got, LoanCredit)
	}
	if sc := file.Batches[0].GetHeader().ServiceClassCode; sc != CreditsOnly {
		t.Errorf("batch header ServiceClassCode = %d, want %d", sc, CreditsOnly)
	}
	if sc := file.Batches[0].GetControl().ServiceClassCode; sc != CreditsOnly {
		t.Errorf("batch control ServiceClassCode = %d, want %d", sc, CreditsOnly)
	}
}
