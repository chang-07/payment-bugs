package imagecashletter

import (
	"testing"
)

// CashLetterControl.SettlementDate is a conditional field (Validate accepts a zero
// date). A Cash Letter Control record with a blank Settlement Date is parsed to the
// zero time, and SettlementDateField formats the zero time, so the record that is
// written again has the settlement date "00010101" in place of blanks.
func TestFinding20_CashLetterControlBlankSettlementDate(t *testing.T) {
	line := "90" + "000001" + "00000001" + "00000000100000" + "000000001" + "Wells Fargo       " +
		"        " + "0" + "              "
	if len(line) != 80 {
		t.Fatalf("setup: record is %d characters, want 80", len(line))
	}

	clc := NewCashLetterControl()
	clc.Parse(line)
	if err := clc.Validate(); err != nil {
		t.Fatalf("setup: a CashLetterControl without Settlement Date must be valid: %v", err)
	}
	if clc.CashLetterTotalAmount != 100000 || clc.ECEInstitutionName != "Wells Fargo" {
		t.Fatalf("setup: the record was not parsed: %+v", clc)
	}

	if got := clc.SettlementDateField(); got != "        " {
		t.Errorf("SettlementDateField() = %q, want 8 blanks", got)
	}
	if got := clc.String(); got != line {
		t.Errorf("record after Parse+String:\n got %q\nwant %q", got, line)
	}
}
