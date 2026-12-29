package ach

import (
	"testing"
)

// The Entry Hash of a file control record is the sum of the batch entry
// hashes, keeping only the 10 low-order digits. A file built by File.Create
// has to be accepted by File.Validate, also when that sum needs 11 digits.
func TestFinding12_ADVFileControlEntryHashKeepsTenDigits(t *testing.T) {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "190816"
	fh.FileCreationTime = "1055"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	file := NewFile().SetHeader(fh)

	const batches, entriesPerBatch = 2, 60
	for b := 0; b < batches; b++ {
		bh := NewBatchHeader()
		bh.ServiceClassCode = AutomatedAccountingAdvices
		bh.StandardEntryClassCode = ADV
		bh.CompanyName = "Your Company, inc"
		bh.CompanyIdentification = "121042882"
		bh.CompanyEntryDescription = "Accounting"
		bh.ODFIIdentification = "12104288"
		bh.EffectiveEntryDate = "190816"
		bh.OriginatorStatusCode = 0

		batch := NewBatchADV(bh)
		for i := 1; i <= entriesPerBatch; i++ {
			entry := NewADVEntryDetail()
			entry.TransactionCode = CreditForDebitsOriginated
			entry.SetRDFI("987654320")
			entry.DFIAccountNumber = "744-5678-99"
			entry.Amount = 50000
			entry.AdviceRoutingNumber = "121042882"
			entry.FileIdentification = "11131"
			entry.ACHOperatorData = ""
			entry.IndividualName = "Name"
			entry.DiscretionaryData = ""
			entry.Addenda99 = nil
			entry.ACHOperatorRoutingNumber = "01100001"
			entry.JulianDay = 50
			entry.SequenceNumber = i
			batch.AddADVEntry(entry)
		}
		if err := batch.Create(); err != nil {
			t.Fatalf("test setup: batch.Create: %v", err)
		}
		file.AddBatch(batch)
	}

	if err := file.Create(); err != nil {
		t.Fatalf("File.Create: %v", err)
	}

	// 120 entries * 98765432 = 11851851840 -> the 10 low-order digits are 1851851840
	const want = 1851851840
	if got := file.ADVControl.EntryHash; got != want {
		t.Errorf("ADVControl.EntryHash=%d, want %d", got, want)
	}
	if err := file.Validate(); err != nil {
		t.Errorf("file built by File.Create is rejected by File.Validate: %v", err)
	}
}
