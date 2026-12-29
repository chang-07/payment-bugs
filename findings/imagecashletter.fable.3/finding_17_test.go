package imagecashletter

import (
	"strconv"
	"strings"
	"testing"
)

// Finding 17: a Cash Letter Control record with no Settlement Date is written with the
// date "00010101".
//
// Settlement Date (positions 58-65) is conditional. A conditional field that is not used
// must be all blanks, and a date that is present must have a year from 1993 to 9999.
// Reading a record with a blank settlement date and writing it again changes the field
// to the year 0001.
func TestFinding17_BlankSettlementDateStaysValid(t *testing.T) {
	line := "90" + // record type
		"000001" + // bundle count
		"00000001" + // items count
		"00000000100000" + // total amount
		"000000002" + // images count
		"Wells Fargo       " + // ECE institution name
		"        " + // settlement date: not used
		"0" + // credit total indicator
		strings.Repeat(" ", 14) // reserved
	if len(line) != 80 {
		t.Fatalf("setup: record is %d characters", len(line))
	}

	clc := NewCashLetterControl()
	clc.Parse(line)
	if err := clc.Validate(); err != nil {
		t.Fatalf("a Cash Letter Control with no settlement date must be valid: %v", err)
	}
	if clc.CashLetterTotalAmount != 100000 || clc.CashLetterItemsCount != 1 {
		t.Fatalf("setup: parsed amount %d / items %d", clc.CashLetterTotalAmount, clc.CashLetterItemsCount)
	}

	out := clc.String()
	if len(out) != 80 {
		t.Fatalf("record is %d characters, want 80", len(out))
	}
	date := out[57:65]
	if date == "        " {
		return
	}
	year, err := strconv.Atoi(date[:4])
	if err != nil || year < 1993 {
		t.Errorf("settlement date written as %q: must be blank or a date from year 1993 on", date)
	}
}
