package ach

import "testing"

// An MTE forward entry without the mandatory Addenda02 must be rejected with an error,
// not crash the validator with a nil pointer dereference.
func TestFinding03_MTEMissingAddenda02DoesNotPanic(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.CompanyName = "Merchant with ATM"
	bh.CompanyIdentification = "231380104"
	bh.StandardEntryClassCode = MTE
	bh.CompanyEntryDescription = "CASH WITHDRAW"
	bh.EffectiveEntryDate = "300102"
	bh.ODFIIdentification = "23138010"

	ed := NewEntryDetail()
	ed.TransactionCode = CheckingDebit
	ed.SetRDFI("031300012")
	ed.DFIAccountNumber = "744-5678-99"
	ed.Amount = 10000
	ed.SetOriginalTraceNumber("031300010000001")
	ed.SetReceivingCompany("JANE DOE")
	ed.SetTraceNumber("23138010", 1)

	batch := NewBatchMTE(bh)
	batch.AddEntry(ed)

	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("Create panicked: %v", r)
			}
		}()
		err = batch.Create()
	}()
	if err == nil {
		t.Error("expected an error for an MTE entry without Addenda02")
	}
}
