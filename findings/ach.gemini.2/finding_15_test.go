package ach

import (
	"testing"
)

func TestFinding15_IATEntryDetailValidateRejectsNegativeAndOverflowAmount(t *testing.T) {
	newEntry := func(amount int) *IATEntryDetail {
		ed := NewIATEntryDetail()
		ed.TransactionCode = CheckingCredit
		ed.SetRDFI("231380104")
		ed.AddendaRecords = 7
		ed.DFIAccountNumber = "123456789"
		ed.Amount = amount
		ed.AddendaRecordIndicator = 1
		ed.SetTraceNumber("12104288", 1)
		return ed
	}

	t.Run("negative amount", func(t *testing.T) {
		ed := newEntry(-100)
		if err := ed.Validate(); err == nil {
			t.Errorf("IATEntryDetail.Validate() accepted negative Amount %d, want error", ed.Amount)
		}
	})

	t.Run("overflow amount exceeding 10 digits", func(t *testing.T) {
		ed := newEntry(NachaEntryAmountLimit + 1)
		if err := ed.Validate(); err == nil {
			t.Errorf("IATEntryDetail.Validate() accepted overflowing Amount %d (formats as %q), want error", ed.Amount, ed.AmountField())
		}
	})
}
