package ach

import (
	"strings"
	"testing"
)

// For IAT returns the Addenda99 AddendaInformation field holds the original
// forward entry payment amount in characters 1-10 and the addenda information
// in characters 11-44. The getter must not include a digit of the amount.
func TestFinding03_IATAddendaInformationFieldExcludesPaymentAmount(t *testing.T) {
	addenda99 := NewAddenda99()
	addenda99.IATPaymentAmount("0000100000")
	addenda99.IATAddendaInformation("Authorization Revoked")

	if got := addenda99.IATPaymentAmountField(); got != 100000 {
		t.Fatalf("IATPaymentAmountField()=%d, want 100000", got)
	}

	got := addenda99.IATAddendaInformationField()
	if strings.TrimSpace(got) != "Authorization Revoked" {
		t.Errorf("IATAddendaInformationField()=%q, want %q", got, "Authorization Revoked")
	}
}

func TestFinding03_IATAddendaInformationFieldFullWidth(t *testing.T) {
	info := "ABCDEFGHIJKLMNOPQRSTUVWXYZ01234567" // 34 characters
	if len(info) != 34 {
		t.Fatalf("test setup: info is %d characters", len(info))
	}

	addenda99 := NewAddenda99()
	addenda99.IATPaymentAmount("0000012345")
	addenda99.IATAddendaInformation(info)

	if got := addenda99.IATAddendaInformationField(); got != info {
		t.Errorf("IATAddendaInformationField()=%q, want %q", got, info)
	}
}
