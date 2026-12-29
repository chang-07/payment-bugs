package ach

import (
	"strings"
	"testing"
)

// In an IAT return, AddendaInformation holds the original payment amount in
// characters 1-10 and the addenda information in the remaining 34 characters.
func TestFinding04_IATAddendaInformationField(t *testing.T) {
	a := NewAddenda99()
	a.IATPaymentAmount("0000100000")
	a.IATAddendaInformation("Authorization Revoked")

	if got := a.IATPaymentAmountField(); got != 100000 {
		t.Fatalf("IATPaymentAmountField() = %d", got)
	}
	got := a.IATAddendaInformationField()
	if strings.TrimSpace(got) != "Authorization Revoked" {
		t.Errorf("IATAddendaInformationField() = %q, want %q", got, "Authorization Revoked")
	}

	// A full 34 character value must come back unchanged.
	full := "ABCDEFGHIJKLMNOPQRSTUVWXYZ12345678"
	b := NewAddenda99()
	b.IATPaymentAmount("0000012345")
	b.IATAddendaInformation(full)
	if got := b.IATAddendaInformationField(); got != full {
		t.Errorf("IATAddendaInformationField() = %q, want %q", got, full)
	}

	// Same when the record is read from a file.
	line := "799R01231380100000001      121042880000100000Authorization Revoked             231380100000001"
	c := NewAddenda99()
	c.Parse(line)
	if got := strings.TrimSpace(c.IATAddendaInformationField()); got != "Authorization Revoked" {
		t.Errorf("parsed IATAddendaInformationField() = %q, want %q", got, "Authorization Revoked")
	}
}
