package ach

import (
	"testing"
)

func TestFinding23_IATEntryDetailValidateRejectsInvalidAmount(t *testing.T) {
	t.Run("negative amount", func(t *testing.T) {
		ed := mockIATEntryDetail()
		ed.Amount = -100

		if err := ed.Validate(); err == nil {
			t.Errorf("IATEntryDetail.Validate() = nil for negative amount %d; want error", ed.Amount)
		}
	})

	t.Run("amount exceeding 10-digit NACHA maximum", func(t *testing.T) {
		ed := mockIATEntryDetail()
		ed.Amount = NachaEntryAmountLimit + 1 // 10000000000, silently truncates to "0000000000" in AmountField()

		if err := ed.Validate(); err == nil {
			t.Errorf("IATEntryDetail.Validate() = nil for overflow amount %d (formatted as %q); want error", ed.Amount, ed.AmountField())
		}
	})
}
