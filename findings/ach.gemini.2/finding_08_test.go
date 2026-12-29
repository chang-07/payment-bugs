package ach

import (
	"testing"
)

func TestFinding08_FileCreateADVTruncatesEntryHashTo10Digits(t *testing.T) {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260115"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	newADVBatch := func(batchNum int) *BatchADV {
		bh := NewBatchHeader()
		bh.ServiceClassCode = AutomatedAccountingAdvices
		bh.CompanyName = "ACH Operator"
		bh.CompanyIdentification = "121042882"
		bh.StandardEntryClassCode = ADV
		bh.CompanyEntryDescription = "ADVICE"
		bh.EffectiveEntryDate = "260115"
		bh.OriginatorStatusCode = 0
		bh.ODFIIdentification = "12104288"
		bh.BatchNumber = batchNum

		b := NewBatchADV(bh)
		// 100 entries with RDFI 99999999 (check digit 2) -> batch EntryHash = 9,999,999,900
		for seq := 1; seq <= 100; seq++ {
			e := NewADVEntryDetail()
			e.TransactionCode = CreditForDebitsOriginated
			e.SetRDFI("999999992")
			e.DFIAccountNumber = "123456789"
			e.Amount = 100
			e.AdviceRoutingNumber = "121042882"
			e.IndividualName = "Receiver Bank"
			e.ACHOperatorRoutingNumber = "01100001"
			e.JulianDay = 15
			e.SequenceNumber = seq
			b.AddADVEntry(e)
		}
		if err := b.Create(); err != nil {
			t.Fatalf("BatchADV.Create() failed: %v", err)
		}
		return b
	}

	file := NewFile()
	file.SetHeader(fh)
	// Two batches with hash 9,999,999,900 each -> sum is 19,999,999,800 (11 digits)
	// Truncated to 10 least significant digits: 9,999,999,800
	file.AddBatch(newADVBatch(1))
	file.AddBatch(newADVBatch(2))

	if err := file.Create(); err != nil {
		t.Fatalf("file.Create() failed: %v", err)
	}

	const wantHash = 9999999800
	if file.ADVControl.EntryHash != wantHash {
		t.Errorf("ADVControl.EntryHash = %d, want %d (truncated to 10 digits)", file.ADVControl.EntryHash, wantHash)
	}
	if err := file.Validate(); err != nil {
		t.Errorf("ADV file with large entry hash should validate, got error: %v", err)
	}
}
