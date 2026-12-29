package ach

import "testing"

// TRC/TRX entries keep the Process Control Field in characters 1-6 and the
// Item Research Number in characters 7-22 of IndividualName.
func TestFinding03_ItemResearchNumber(t *testing.T) {
	e := NewEntryDetail()
	e.SetProcessControlField("CHECK1")
	e.SetItemResearchNumber("182726")

	if got := e.ProcessControlField(); got != "CHECK1" {
		t.Fatalf("ProcessControlField() = %q", got)
	}
	if got := e.ItemResearchNumber(); got != "182726" {
		t.Errorf("ItemResearchNumber() = %q, want %q", got, "182726")
	}

	// full width value
	e2 := NewEntryDetail()
	e2.SetProcessControlField("ABCDEF")
	e2.SetItemResearchNumber("1234567890123456")
	if got := e2.ItemResearchNumber(); got != "1234567890123456" {
		t.Errorf("ItemResearchNumber() = %q, want %q", got, "1234567890123456")
	}

	// as parsed from a record: IndividualName is columns 55-76
	e3 := NewEntryDetail()
	e3.IndividualName = "CHECK1" + "9876543210987654"
	if got := e3.ItemResearchNumber(); got != "9876543210987654" {
		t.Errorf("ItemResearchNumber() = %q, want %q", got, "9876543210987654")
	}
}
