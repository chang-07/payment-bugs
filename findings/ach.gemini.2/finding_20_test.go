package ach

import (
	"testing"
)

func TestFinding20_BatchMTEMissingAddenda02ReturnsErrorWithoutPanic(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.CompanyName = "ATM Corp"
	bh.CompanyIdentification = "121042882"
	bh.StandardEntryClassCode = MTE
	bh.CompanyEntryDescription = "CASHWD"
	bh.EffectiveEntryDate = "260115"
	bh.ODFIIdentification = "12104288"

	ed := NewEntryDetail()
	ed.TransactionCode = CheckingDebit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "123456789"
	ed.Amount = 2000
	ed.IdentificationNumber = "1234567890"
	ed.IndividualName = "Jane Doe"
	ed.AddendaRecordIndicator = 0
	ed.Addenda02 = nil // missing mandatory Addenda02 for forward MTE entry
	ed.SetTraceNumber(bh.ODFIIdentification, 1)

	batch := NewBatchMTE(bh)
	batch.AddEntry(ed)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("BatchMTE.Create()/Validate() panicked on missing Addenda02 instead of returning an error: %v", r)
		}
	}()

	err := batch.Create()
	if err == nil {
		t.Errorf("BatchMTE.Create() should return an error when mandatory Addenda02 is missing")
	}
}
