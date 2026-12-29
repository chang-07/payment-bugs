package ach

import (
	"testing"
	"time"
)

func TestFinding24_BatchCIEAllowsReversalDebits(t *testing.T) {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260115"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	bh := NewBatchHeader()
	bh.ServiceClassCode = CreditsOnly
	bh.CompanyName = "Bill Pay Corp"
	bh.CompanyIdentification = "121042882"
	bh.StandardEntryClassCode = CIE
	bh.CompanyEntryDescription = "BILLPAY"
	bh.EffectiveEntryDate = "260115"
	bh.ODFIIdentification = "12104288"

	ed := NewEntryDetail()
	ed.TransactionCode = CheckingCredit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "123456789"
	ed.Amount = 15000
	ed.IndividualName = "Jane Doe"
	ed.IdentificationNumber = "ACCT-001"
	ed.SetTraceNumber(bh.ODFIIdentification, 1)

	batch := NewBatchCIE(bh)
	batch.AddEntry(ed)
	if err := batch.Create(); err != nil {
		t.Fatalf("BatchCIE.Create() failed: %v", err)
	}

	file := NewFile()
	file.SetHeader(fh)
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("file.Create() failed: %v", err)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("initial CIE file should validate: %v", err)
	}

	if err := file.Reversal(time.Date(2026, 1, 16, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("file.Reversal() failed: %v", err)
	}
	if err := file.Create(); err != nil {
		t.Fatalf("file.Create() after Reversal failed: %v", err)
	}
	if err := file.Validate(); err != nil {
		t.Errorf("reversed CIE file should pass validation, got error: %v", err)
	}
}
