package ach

import (
	"strconv"
	"testing"
)

// The ADV file control stores the sum of the batch entry hashes without limiting it to
// 10 digits, while validation keeps only the 10 least significant digits. Any ADV file whose
// entry hash exceeds 9,999,999,999 therefore fails its own validation, although the
// non-ADV path truncates the sum correctly.
func TestFinding09ADVFileEntryHashIsTruncatedLikeValidation(t *testing.T) {
	file := NewFile()
	file.Header.ImmediateDestination = "121042882"
	file.Header.ImmediateOrigin = "121042882"
	file.Header.FileCreationDate = "250101"
	file.Header.FileCreationTime = "1200"

	for b := 1; b <= 2; b++ {
		bh := NewBatchHeader()
		bh.ServiceClassCode = AutomatedAccountingAdvices
		bh.StandardEntryClassCode = ADV
		bh.CompanyName = "ACH OPERATOR"
		bh.CompanyIdentification = "1234567890"
		bh.CompanyEntryDescription = "ADVICE"
		bh.ODFIIdentification = "12104288"
		bh.OriginatorStatusCode = 0
		bh.BatchNumber = b

		batch := NewBatchADV(bh)
		for i := 0; i < 60; i++ {
			entry := NewADVEntryDetail()
			entry.TransactionCode = CreditForDebitsOriginated
			entry.RDFIIdentification = "99999999"
			entry.CheckDigit = strconv.Itoa(CalculateCheckDigit("99999999"))
			entry.DFIAccountNumber = "123456"
			entry.Amount = 100
			entry.AdviceRoutingNumber = "121042882"
			entry.FileIdentification = "A0001"
			entry.IndividualName = "ADVICE RECEIVER"
			entry.AddendaRecordIndicator = 0
			entry.ACHOperatorRoutingNumber = "12104288"
			entry.JulianDay = 1
			batch.AddADVEntry(entry)
		}
		if err := batch.Create(); err != nil {
			t.Fatalf("batch %d Create: %v", b, err)
		}
		file.AddBatch(batch)
	}

	if err := file.Create(); err != nil {
		t.Fatalf("file Create: %v", err)
	}
	// NACHA: keep the 10 least significant digits of the sum (1,999,999,880 of 11,999,999,880).
	if got := file.ADVControl.EntryHash; got != 1999999880 {
		t.Fatalf("file control EntryHash = %d, want 1999999880", got)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("file Validate: %v", err)
	}
}
