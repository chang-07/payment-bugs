package imagecashletter

import (
	"strings"
	"testing"
)

// Return Record (type 31), field 9 "Forward Bundle Date" (positions 46-53)
// is conditional. A conditional field that is not used "shall contain all
// blanks regardless of the data type". A return without a forward bundle
// date must therefore be written with blanks, not with the date 0001-01-01.
func TestFinding19_ReturnDetailBlankForwardBundleDate(t *testing.T) {
	record := "31" + // record type
		"03130001" + // payor bank routing number
		"2" + // check digit
		"             5558881" + // on-us
		"0000100000" + // item amount
		"A" + // return reason
		"00" + // addendum count
		"G" + // documentation type indicator
		strings.Repeat(" ", 8) + // forward bundle date (not used)
		"1              " + // ECE institution item sequence number
		" " + // external processing code
		"2" + // return notification indicator
		"B" + // archive type indicator
		"0" + // times returned
		strings.Repeat(" ", 8) // reserved
	if len(record) != 80 {
		t.Fatalf("bad fixture length %d", len(record))
	}

	rd := NewReturnDetail()
	rd.Parse(record)
	if err := rd.Validate(); err != nil {
		t.Fatalf("return without a forward bundle date was rejected: %v", err)
	}
	if rd.ItemAmount != 100000 || rd.ReturnReason != "A" {
		t.Fatalf("fixture error: parsed amount %d reason %q", rd.ItemAmount, rd.ReturnReason)
	}
	if !rd.ForwardBundleDate.IsZero() {
		t.Fatalf("ForwardBundleDate = %v, want the zero value for a blank field", rd.ForwardBundleDate)
	}

	if got := rd.ForwardBundleDateField(); got != strings.Repeat(" ", 8) {
		t.Errorf("ForwardBundleDateField() = %q for an unset date, want 8 blanks", got)
	}
	written := rd.String()
	if len(written) != 80 {
		t.Fatalf("written record has %d bytes, want 80", len(written))
	}
	if got := written[45:53]; got != strings.Repeat(" ", 8) {
		t.Errorf("positions 46-53 of the written record are %q, want 8 blanks", got)
	}
}
