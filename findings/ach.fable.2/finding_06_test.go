package ach

import (
	"testing"
	"time"
)

// An MTE entry without the mandatory Addenda02 record must be rejected with an error.
// It must not crash the program.
func TestFinding06_MTEWithoutAddenda02ReturnsError(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.CompanyName = "Merchant with ATM"
	bh.CompanyIdentification = "231380104"
	bh.StandardEntryClassCode = MTE
	bh.CompanyEntryDescription = "CASH WITHDRAW"
	bh.EffectiveEntryDate = time.Now().AddDate(0, 0, 1).Format("060102")
	bh.ODFIIdentification = "23138010"

	entry := NewEntryDetail()
	entry.TransactionCode = CheckingDebit
	entry.SetRDFI("031300012")
	entry.DFIAccountNumber = "744-5678-99"
	entry.Amount = 10000
	entry.SetOriginalTraceNumber("031300010000001")
	entry.SetReceivingCompany("JANE DOE")
	entry.SetTraceNumber("23138010", 1)
	// no Addenda02 on purpose

	batch := NewBatchMTE(bh)
	batch.AddEntry(entry)

	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("BatchMTE.Create panicked instead of returning an error: %v", r)
			}
		}()
		err = batch.Create()
	}()
	if err == nil {
		t.Error("expected an error for an MTE entry without Addenda02")
	}

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("BatchMTE.InvalidEntries panicked: %v", r)
			}
		}()
		if invalid := batch.InvalidEntries(); len(invalid) == 0 {
			t.Error("expected InvalidEntries to report the entry without Addenda02")
		}
	}()
}
