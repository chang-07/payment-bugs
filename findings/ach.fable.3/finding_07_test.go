package ach

import (
	"testing"
)

func finding07MTEBatch() *BatchMTE {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.StandardEntryClassCode = MTE
	bh.CompanyName = "Merchant with ATM"
	bh.CompanyIdentification = "231380104"
	bh.CompanyEntryDescription = "CASH WITHDRAW"
	bh.ODFIIdentification = "23138010"
	bh.EffectiveEntryDate = "190816"

	ed := NewEntryDetail()
	ed.TransactionCode = SavingsDebit
	ed.SetRDFI("031300012")
	ed.DFIAccountNumber = "744-5678-99"
	ed.Amount = 10000
	ed.SetOriginalTraceNumber("031300010000001")
	ed.SetReceivingCompany("JANE DOE")
	ed.SetTraceNumber(bh.ODFIIdentification, 1)
	ed.IdentificationNumber = "JANE DOE"
	// The mandatory Addenda02 record is missing.

	batch := NewBatchMTE(bh)
	batch.AddEntry(ed)
	return batch
}

// An MTE entry needs exactly one Addenda02 record. A batch without it has to
// be rejected with an error (as POS and SHR batches do), it must not crash.
func TestFinding07_BatchMTEWithoutAddenda02ReturnsError(t *testing.T) {
	batch := finding07MTEBatch()

	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("BatchMTE.Create panicked for an entry without Addenda02: %v", r)
			}
		}()
		err = batch.Create()
	}()
	if err == nil {
		t.Fatal("BatchMTE.Create accepted an entry without Addenda02")
	}
}

func TestFinding07_BatchMTEInvalidEntriesWithoutAddenda02(t *testing.T) {
	batch := finding07MTEBatch()

	var invalid []InvalidEntry
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("BatchMTE.InvalidEntries panicked for an entry without Addenda02: %v", r)
			}
		}()
		invalid = batch.InvalidEntries()
	}()
	if len(invalid) == 0 {
		t.Fatal("BatchMTE.InvalidEntries reported nothing for an entry without Addenda02")
	}
}
