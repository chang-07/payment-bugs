package ach

import (
	"strings"
	"testing"
)

// POP entries keep three sub-fields in the Identification Number field:
// check serial number (characters 1-9), terminal city (10-13) and terminal
// state (14-15). Fields are measured in characters, so a character that needs
// more than one byte must not shift the fields that follow it.
func TestFinding11_POPSubFieldsAreCountedInCharacters(t *testing.T) {
	// Control with plain ASCII data.
	ascii := NewEntryDetail()
	ascii.SetPOPCheckSerialNumber("AB3456789")
	ascii.SetPOPTerminalCity("PHIL")
	ascii.SetPOPTerminalState("PA")
	if ascii.POPTerminalCityField() != "PHIL" || ascii.POPTerminalStateField() != "PA" {
		t.Fatalf("test setup: city=%q state=%q", ascii.POPTerminalCityField(), ascii.POPTerminalStateField())
	}

	ed := NewEntryDetail()
	ed.SetPOPCheckSerialNumber("ÀB3456789")
	ed.SetPOPTerminalCity("PHIL")
	ed.SetPOPTerminalState("PA")

	if got := ed.POPCheckSerialNumberField(); got != "ÀB3456789" {
		t.Errorf("POPCheckSerialNumberField()=%q, want %q", got, "ÀB3456789")
	}
	if got := ed.POPTerminalCityField(); got != "PHIL" {
		t.Errorf("POPTerminalCityField()=%q, want %q", got, "PHIL")
	}
	if got := ed.POPTerminalStateField(); got != "PA" {
		t.Errorf("POPTerminalStateField()=%q, want %q", got, "PA")
	}
}

// The same applies to the SHR sub-fields of the Identification Number field.
func TestFinding11_SHRSubFieldsAreCountedInCharacters(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetSHRCardExpirationDate("É125")
	ed.SetSHRDocumentReferenceNumber("12345678910")

	if got := strings.TrimSpace(ed.SHRDocumentReferenceNumberField()); got != "12345678910" {
		t.Errorf("SHRDocumentReferenceNumberField()=%q, want %q", got, "12345678910")
	}
}
