package ach

import (
	"strings"
	"testing"
)

func TestFinding03_Addenda99IATAddendaInformationFieldOffset(t *testing.T) {
	a := NewAddenda99()
	a.IATPaymentAmount("0000123456")
	a.IATAddendaInformation("Authorization Revoked")

	if got := a.IATPaymentAmountField(); got != 123456 {
		t.Fatalf("IATPaymentAmountField() = %d, want 123456", got)
	}

	got := a.IATAddendaInformationField()
	want := "Authorization Revoked             " // 34 chars
	if len(got) != 34 {
		t.Errorf("IATAddendaInformationField() length = %d, want 34", len(got))
	}
	if got != want {
		t.Errorf("IATAddendaInformationField() = %q (trimmed %q), want %q", got, strings.TrimSpace(got), want)
	}
}
