package imagecashletter

import (
	"strconv"
	"strings"
	"testing"
)

// Finding 18: a Return Detail record with no Forward Bundle Date is written with the
// date "00010101".
//
// Forward Bundle Date (positions 46-53) is conditional. A conditional field that is not
// used must be all blanks. Reading a return with a blank date and writing it again
// changes the field to the year 0001.
func TestFinding18_BlankForwardBundleDateStaysValid(t *testing.T) {
	line := "31" + // record type
		"03130001" + // payor bank routing number
		"2" + // check digit
		"             5558881" + // on-us
		"0000100000" + // item amount
		"A" + // return reason
		"00" + // addendum count
		"G" + // documentation type indicator
		"        " + // forward bundle date: not used
		"000000000000001" + // ECE institution item sequence number
		" " + // external processing code
		"2" + // return notification indicator
		"B" + // archive type indicator
		"0" + // times returned
		strings.Repeat(" ", 8) // reserved
	if len(line) != 80 {
		t.Fatalf("setup: record is %d characters", len(line))
	}

	rd := NewReturnDetail()
	rd.Parse(line)
	if err := rd.Validate(); err != nil {
		t.Fatalf("a Return Detail with no forward bundle date must be valid: %v", err)
	}
	if rd.ItemAmount != 100000 {
		t.Fatalf("setup: parsed amount %d", rd.ItemAmount)
	}

	out := rd.String()
	if len(out) != 80 {
		t.Fatalf("record is %d characters, want 80", len(out))
	}
	date := out[45:53]
	if date == "        " {
		return
	}
	year, err := strconv.Atoi(date[:4])
	if err != nil || year < 1993 {
		t.Errorf("forward bundle date written as %q: must be blank or a date from year 1993 on", date)
	}
}
