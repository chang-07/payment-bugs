package ach

import (
	"strings"
	"testing"
)

// TRC/XCK entries store the Process Control Field in characters 1-6 of the
// IndividualName field and the Item Research Number in characters 7-22.
// The getter must return exactly what the setter stored.
func TestFinding01_ItemResearchNumberReadsCorrectPositions(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("CHECK1")
	ed.SetItemResearchNumber("182726")

	if got := strings.TrimSpace(ed.ProcessControlField()); got != "CHECK1" {
		t.Fatalf("ProcessControlField()=%q, want %q", got, "CHECK1")
	}
	if got := strings.TrimSpace(ed.ItemResearchNumber()); got != "182726" {
		t.Errorf("ItemResearchNumber()=%q, want %q", got, "182726")
	}
}

func TestFinding01_ItemResearchNumberFullWidth(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("ABCDEF")
	ed.SetItemResearchNumber("1234567890123456")

	if got := ed.ItemResearchNumber(); got != "1234567890123456" {
		t.Errorf("ItemResearchNumber()=%q, want %q", got, "1234567890123456")
	}
}
