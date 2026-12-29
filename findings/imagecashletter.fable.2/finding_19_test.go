package imagecashletter

import (
	"testing"
)

// ReturnDetail.ForwardBundleDate is a conditional field. A conditional field that is
// not used must be blank, but ForwardBundleDateField formats the zero time, so the
// Return record gets the date "00010101".
func TestFinding19_ReturnDetailBlankForwardBundleDate(t *testing.T) {
	rd := NewReturnDetail()
	rd.PayorBankRoutingNumber = "03130001"
	rd.PayorBankCheckDigit = "2"
	rd.OnUs = "5558881"
	rd.ItemAmount = 100000
	rd.ReturnReason = "A"
	rd.AddendumCount = 0
	rd.DocumentationTypeIndicator = "G"
	rd.EceInstitutionItemSequenceNumber = "1"
	rd.ReturnNotificationIndicator = "2"
	rd.ArchiveTypeIndicator = "B"
	// rd.ForwardBundleDate is not set
	if err := rd.Validate(); err != nil {
		t.Fatalf("setup: a ReturnDetail without ForwardBundleDate must be valid: %v", err)
	}

	if got := rd.ForwardBundleDateField(); got != "        " {
		t.Errorf("ForwardBundleDateField() = %q, want 8 blanks", got)
	}
	record := rd.String()
	if len(record) != 80 {
		t.Fatalf("record is %d characters, want 80", len(record))
	}
	if got := record[45:53]; got != "        " {
		t.Errorf("Forward Bundle Date (positions 46-53) = %q, want 8 blanks", got)
	}
}

// A Return record with a blank Forward Bundle Date must not get a date when it is
// parsed and written again.
func TestFinding19_ReturnDetailBlankForwardBundleDateRoundTrip(t *testing.T) {
	line := "31" + "03130001" + "2" + "             5558881" + "0000100000" + "A" + "00" + "G" +
		"        " + "1              " + " " + "2" + "B" + "0" + "        "
	if len(line) != 80 {
		t.Fatalf("setup: record is %d characters, want 80", len(line))
	}

	rd := NewReturnDetail()
	rd.Parse(line)
	if err := rd.Validate(); err != nil {
		t.Fatalf("setup: the parsed ReturnDetail must be valid: %v", err)
	}
	if got := rd.String(); got != line {
		t.Errorf("record after Parse+String:\n got %q\nwant %q", got, line)
	}
}
