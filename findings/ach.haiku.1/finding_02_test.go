package ach

import "testing"

// A forward MTE entry must carry an Addenda02. BatchMTE.InvalidEntries reads
// entry.Addenda02.TerminalState without a nil check, so validating such a batch
// panics instead of returning the missing-addenda error.
func TestFinding02MTEForwardEntryWithoutAddenda02DoesNotPanic(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = MixedDebitsAndCredits
	bh.CompanyName = "ACME MOBILE"
	bh.CompanyIdentification = "1234567890"
	bh.StandardEntryClassCode = MTE
	bh.CompanyEntryDescription = "MOBILE"
	bh.ODFIIdentification = "12104288"
	bh.BatchNumber = 1

	batch := NewBatchMTE(bh)

	ed := NewEntryDetail()
	ed.TransactionCode = CheckingDebit
	ed.SetRDFI("121042882")
	ed.DFIAccountNumber = "123456789"
	ed.Amount = 1500
	ed.IndividualName = "JANE DOE"
	ed.IdentificationNumber = "MOBILE0001"
	ed.TraceNumber = "121042880000001"
	ed.AddendaRecordIndicator = 0
	batch.AddEntry(ed)

	if err := batch.build(); err != nil {
		t.Fatalf("build() unexpected error: %v", err)
	}

	var err error
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("Validate() panicked: %v", r)
			}
		}()
		err = batch.Validate()
	}()
	if err == nil {
		t.Fatal("Validate() accepted a forward MTE entry without Addenda02")
	}
}
