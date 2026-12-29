package ach

import (
	"strings"
	"testing"
)

// IAT return Addenda99 stores the 10-character payment amount first, then the 34-character
// Addenda Information. IATAddendaInformationField reads from the wrong offset, so it returns
// a digit of the amount and drops the last character of the information text.
func TestFinding04IATAddendaInformationFieldReturnsWhatWasSet(t *testing.T) {
	addenda := NewAddenda99()
	addenda.ReturnCode = "R07"
	addenda.IATPaymentAmount("0000100000")
	addenda.IATAddendaInformation("Authorization Revoked")

	want := "Authorization Revoked" + strings.Repeat(" ", 34-len("Authorization Revoked"))
	if got := addenda.IATAddendaInformationField(); got != want {
		t.Fatalf("IATAddendaInformationField() = %q, want %q", got, want)
	}
	if got := addenda.IATPaymentAmountField(); got != 100000 {
		t.Fatalf("IATPaymentAmountField() = %d, want 100000", got)
	}
}
