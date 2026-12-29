package ach

import "testing"

// Addenda99.IATAddendaInformationField must return the 34 characters that follow the
// 10 character payment amount (positions 11-44 of AddendaInformation).
func TestFinding01_IATAddendaInformationField(t *testing.T) {
	a := NewAddenda99()
	a.IATPaymentAmount("0000100000")
	a.IATAddendaInformation("Authorization Revoked")

	if got := a.IATPaymentAmountField(); got != 100000 {
		t.Fatalf("payment amount = %d", got)
	}
	got := a.IATAddendaInformationField()
	want := "Authorization Revoked             "
	if got != want {
		t.Errorf("IATAddendaInformationField = %q, want %q", got, want)
	}
}
