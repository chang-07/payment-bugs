package ach

import (
	"strconv"
	"testing"
)

func finding11Batch(t *testing.T, number int) Batcher {
	t.Helper()

	bh := NewBatchHeader()
	bh.ServiceClassCode = AutomatedAccountingAdvices
	bh.StandardEntryClassCode = ADV
	bh.CompanyName = "Your Company, inc"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = "Accounting"
	bh.ODFIIdentification = "12104288"
	bh.OriginatorStatusCode = 0
	bh.EffectiveEntryDate = "190816"
	bh.BatchNumber = number

	batch, err := NewBatch(bh)
	if err != nil {
		t.Fatal(err)
	}
	for seq := 1; seq <= 70; seq++ {
		entry := NewADVEntryDetail()
		entry.TransactionCode = CreditForDebitsOriginated
		entry.RDFIIdentification = "99999999"
		entry.CheckDigit = strconv.Itoa(CalculateCheckDigit("99999999"))
		entry.DFIAccountNumber = "744-5678-99"
		entry.Amount = 50000
		entry.AdviceRoutingNumber = "121042882"
		entry.FileIdentification = "11131"
		entry.IndividualName = "Name"
		entry.AddendaRecordIndicator = 0
		entry.ACHOperatorRoutingNumber = "01100001"
		entry.JulianDay = 50
		entry.SequenceNumber = seq
		batch.AddADVEntry(entry)
	}
	if err := batch.Create(); err != nil {
		t.Fatalf("test setup: %v", err)
	}
	return batch
}

// The file control entry hash is a 10 digit field. When the sum of the batch entry hashes
// is longer than 10 digits only the 10 low-order digits are kept. A file built with
// Create() must pass Validate().
func TestFinding11_ADVFileEntryHashIsTruncatedToTenDigits(t *testing.T) {
	file := NewFile()
	file.Header.ImmediateDestination = "231380104"
	file.Header.ImmediateOrigin = "121042882"
	file.Header.FileCreationDate = "190816"
	file.Header.ImmediateDestinationName = "Federal Reserve Bank"
	file.Header.ImmediateOriginName = "My Bank Name"
	file.AddBatch(finding11Batch(t, 1))
	file.AddBatch(finding11Batch(t, 2))

	if err := file.Create(); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !file.IsADV() {
		t.Fatal("test setup: expected an ADV file")
	}

	sum := 0
	for _, b := range file.Batches {
		sum += b.GetADVControl().EntryHash
	}
	if sum < 10000000000 {
		t.Fatalf("test setup: batch entry hashes sum to %d, need more than 10 digits", sum)
	}
	want := sum % 10000000000

	if got := file.ADVControl.EntryHash; got != want {
		t.Errorf("ADVControl.EntryHash = %d, want %d (10 low-order digits of %d)", got, want, sum)
	}
	if err := file.Validate(); err != nil {
		t.Errorf("file built by Create() is not valid: %v", err)
	}
}
