package ach

import "testing"

// TRC/XCK Item Research Number (positions 7-22) is written after the 6-character
// Process Control Field, but the getter reads one character too far to the right.
func TestFinding01ItemResearchNumberGetterReadsWrongPosition(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("CHECK1")
	ed.SetItemResearchNumber("182726")

	if got := ed.ItemResearchNumber(); got != "182726" {
		t.Fatalf("ItemResearchNumber() = %q, want %q", got, "182726")
	}
}

// A single-character Item Research Number is populated, so it must not be reported as empty
// (TRC and XCK treat an empty getter value as a missing required field).
func TestFinding01SingleCharItemResearchNumberIsNotEmpty(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("CHECK1")
	ed.SetItemResearchNumber("7")

	if got := ed.ItemResearchNumber(); got != "7" {
		t.Fatalf("ItemResearchNumber() = %q, want %q", got, "7")
	}
}
