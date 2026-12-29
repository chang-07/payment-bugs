package ach

import "testing"

// TRC: IndividualName holds ProcessControlField (chars 1-6) followed by ItemResearchNumber (chars 7-22).
func TestFinding02_TRCItemResearchNumber(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("PCF123")
	ed.SetItemResearchNumber("ITEMRESEARCH0001")

	if got := ed.ProcessControlField(); got != "PCF123" {
		t.Fatalf("ProcessControlField = %q", got)
	}
	if got := ed.ItemResearchNumber(); got != "ITEMRESEARCH0001" {
		t.Errorf("ItemResearchNumber = %q, want %q", got, "ITEMRESEARCH0001")
	}
}
