package ach

import "testing"

// The Addenda Information of a contested dishonored return holds two return
// reason codes, each written as 2 digits without the leading "R":
// the return reason code (characters 22-23) and the dishonored return reason
// code (characters 42-43).
func TestFinding10_SetContestedAddendaInformationDishonoredReasonCode(t *testing.T) {
	a := NewAddenda99()
	a.SetContestedAddendaInformation(
		"123",             // original settlement date
		"121042880000001", // return trace number
		"124",             // return settlement date
		"R01",             // return reason code
		"121042880000002", // dishonored return trace number
		"125",             // dishonored return settlement date
		"R68",             // dishonored return reason code
	)

	info := a.AddendaInformation
	if len(info) != 44 {
		t.Fatalf("AddendaInformation is %d characters, want 44: %q", len(info), info)
	}
	if got := info[21:23]; got != "01" {
		t.Errorf("return reason code = %q, want %q", got, "01")
	}
	if got := info[23:38]; got != "121042880000002" {
		t.Errorf("dishonored return trace number = %q", got)
	}
	if got := info[38:41]; got != "125" {
		t.Errorf("dishonored return settlement date = %q", got)
	}
	if got := info[41:43]; got != "68" {
		t.Errorf("dishonored return reason code = %q, want %q", got, "68")
	}

	// With or without the "R" prefix the record must be the same.
	b := NewAddenda99()
	b.SetContestedAddendaInformation("123", "121042880000001", "124", "01", "121042880000002", "125", "68")
	if a.AddendaInformation != b.AddendaInformation {
		t.Errorf("reason codes with an R prefix give %q, without give %q", a.AddendaInformation, b.AddendaInformation)
	}
}
