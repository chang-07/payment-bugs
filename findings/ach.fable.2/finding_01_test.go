package ach

import "testing"

// TRC / XCK entries store ProcessControlField in characters 1-6 and ItemResearchNumber in
// characters 7-22 of the IndividualName field. ItemResearchNumber() must return exactly what
// SetItemResearchNumber() stored.
func TestFinding01_ItemResearchNumberReturnsFullValue(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("ABCDEF")
	ed.SetItemResearchNumber("1234567890123456")

	if got := ed.ProcessControlField(); got != "ABCDEF" {
		t.Fatalf("ProcessControlField = %q, want %q", got, "ABCDEF")
	}
	if got := ed.ItemResearchNumber(); got != "1234567890123456" {
		t.Errorf("ItemResearchNumber = %q, want %q", got, "1234567890123456")
	}
}

func TestFinding01_ItemResearchNumberAfterParse(t *testing.T) {
	// 94 character TRC entry detail: positions 55-60 ProcessControlField, 61-76 ItemResearchNumber
	line := "6272313801041234567890       0000250000123456789      " + "ABCDEF" + "1234567890123456" + "  " + "0" + "121042880000001"
	if len(line) != 94 {
		t.Fatalf("test setup: line is %d characters", len(line))
	}
	ed := NewEntryDetail()
	ed.Parse(line)

	if got := ed.ProcessControlField(); got != "ABCDEF" {
		t.Fatalf("ProcessControlField = %q, want %q", got, "ABCDEF")
	}
	if got := ed.ItemResearchNumber(); got != "1234567890123456" {
		t.Errorf("ItemResearchNumber = %q, want %q", got, "1234567890123456")
	}
}
