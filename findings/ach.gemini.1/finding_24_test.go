package ach

import (
	"testing"
)

func TestFinding24_IATBatchValidateRejectsServiceClassCodeMismatch(t *testing.T) {
	attachMandatoryAddenda := func(ed *IATEntryDetail) {
		ed.Addenda10 = mockAddenda10()
		ed.Addenda11 = mockAddenda11()
		ed.Addenda12 = mockAddenda12()
		ed.Addenda13 = mockAddenda13()
		ed.Addenda14 = mockAddenda14()
		ed.Addenda15 = mockAddenda15()
		ed.Addenda16 = mockAddenda16()
	}

	t.Run("debit entry in CreditsOnly IAT batch", func(t *testing.T) {
		bh := mockIATBatchHeaderFF()
		bh.ServiceClassCode = CreditsOnly

		ed := mockIATEntryDetail()
		ed.TransactionCode = CheckingDebit
		attachMandatoryAddenda(ed)

		batch := NewIATBatch(bh)
		batch.AddEntry(ed)

		if err := batch.Create(); err == nil {
			t.Errorf("IATBatch.Create() = nil for CheckingDebit entry in CreditsOnly (220) batch; want error")
		}
	})

	t.Run("credit entry in DebitsOnly IAT batch", func(t *testing.T) {
		bh := mockIATBatchHeaderFF()
		bh.ServiceClassCode = DebitsOnly

		ed := mockIATEntryDetail()
		ed.TransactionCode = CheckingCredit
		attachMandatoryAddenda(ed)

		batch := NewIATBatch(bh)
		batch.AddEntry(ed)

		if err := batch.Create(); err == nil {
			t.Errorf("IATBatch.Create() = nil for CheckingCredit entry in DebitsOnly (225) batch; want error")
		}
	})
}
