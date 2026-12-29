package ach

import (
	"bytes"
	"testing"
)

// The Entry Hash in a file control record is the sum of the RDFI identification
// numbers, keeping only the 10 low-order digits when the sum is longer. This
// must also hold for ADV (Automated Accounting Advice) files: a file built with
// Create() has to pass its own validation and be writable.
func TestFinding06_ADVFileEntryHashKeepsTenDigits(t *testing.T) {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260105"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	file := NewFile()
	file.SetHeader(fh)

	const batches, perBatch = 2, 70
	for b := 0; b < batches; b++ {
		bh := NewBatchHeader()
		bh.ServiceClassCode = AutomatedAccountingAdvices
		bh.StandardEntryClassCode = ADV
		bh.CompanyName = "Your Company"
		bh.CompanyIdentification = "121042882"
		bh.CompanyEntryDescription = "Accounting"
		bh.EffectiveEntryDate = "260106"
		bh.ODFIIdentification = "12104288"
		bh.OriginatorStatusCode = 0

		batch := NewBatchADV(bh)
		for i := 0; i < perBatch; i++ {
			e := NewADVEntryDetail()
			e.TransactionCode = CreditForDebitsOriginated
			e.SetRDFI("987654320")
			e.DFIAccountNumber = "744-5678-99"
			e.Amount = 50000
			e.AdviceRoutingNumber = "121042882"
			e.FileIdentification = "11131"
			e.IndividualName = "Name"
			e.ACHOperatorRoutingNumber = "01100001"
			e.JulianDay = 50
			e.SequenceNumber = i + 1
			batch.AddADVEntry(e)
		}
		if err := batch.Create(); err != nil {
			t.Fatalf("batch create: %v", err)
		}
		file.AddBatch(batch)
	}

	if err := file.Create(); err != nil {
		t.Fatalf("file create: %v", err)
	}

	// 140 entries * 98765432 = 13,827,160,480 -> keep the low-order 10 digits
	const want = 3827160480
	if file.ADVControl.EntryHash != want {
		t.Errorf("ADV file control EntryHash = %d, want %d", file.ADVControl.EntryHash, want)
	}
	if err := file.Validate(); err != nil {
		t.Errorf("file made by Create() does not validate: %v", err)
	}
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Errorf("file made by Create() cannot be written: %v", err)
	}
}
