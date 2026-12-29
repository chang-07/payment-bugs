package ach

import "testing"

// A forward MTE entry without its required Addenda02 record must be reported
// as a validation error. It must not crash the program.
func TestFinding07_MTEEntryWithoutAddenda02(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.StandardEntryClassCode = MTE
	bh.CompanyName = "Merchant with ATM"
	bh.CompanyIdentification = "231380104"
	bh.CompanyEntryDescription = "CASH WITHD"
	bh.EffectiveEntryDate = "260105"
	bh.ODFIIdentification = "23138010"

	e := NewEntryDetail()
	e.TransactionCode = CheckingDebit
	e.SetRDFI("031300012")
	e.DFIAccountNumber = "744-5678-99"
	e.Amount = 10000
	e.SetOriginalTraceNumber("031300010000001")
	e.SetReceivingCompany("JANE DOE")
	e.SetTraceNumber("23138010", 1)
	e.AddendaRecordIndicator = 0
	e.Category = CategoryForward
	// e.Addenda02 is not set

	batch := NewBatchMTE(bh)
	batch.AddEntry(e)

	var err error
	panicked := func() (p interface{}) {
		defer func() { p = recover() }()
		err = batch.Create()
		return nil
	}()
	if panicked != nil {
		t.Fatalf("BatchMTE.Create panicked for an entry without Addenda02: %v", panicked)
	}
	if err == nil {
		t.Error("expected an error for an MTE entry without Addenda02")
	}

	panicked = func() (p interface{}) {
		defer func() { p = recover() }()
		if len(batch.InvalidEntries()) == 0 {
			t.Error("expected InvalidEntries to report the entry without Addenda02")
		}
		return nil
	}()
	if panicked != nil {
		t.Fatalf("BatchMTE.InvalidEntries panicked for an entry without Addenda02: %v", panicked)
	}
}
