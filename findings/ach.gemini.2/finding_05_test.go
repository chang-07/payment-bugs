package ach

import (
	"testing"
)

func TestFinding05_EntryDetailItemResearchNumberOffset(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("CHECK1")
	ed.SetItemResearchNumber("182726")

	if got := ed.ProcessControlField(); got != "CHECK1" {
		t.Fatalf("ProcessControlField() = %q, want %q", got, "CHECK1")
	}
	if got := ed.ItemResearchNumber(); got != "182726" {
		t.Errorf("ItemResearchNumber() = %q, want %q", got, "182726")
	}
}
