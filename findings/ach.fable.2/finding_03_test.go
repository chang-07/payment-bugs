package ach

import (
	"path/filepath"
	"strings"
	"testing"
)

// For IAT returns the Addenda99 AddendaInformation holds the original payment amount in
// characters 1-10 and the addenda information in characters 11-44. The getter for the
// addenda information must not include the last digit of the payment amount.
func TestFinding03_IATAddendaInformationFieldExcludesAmount(t *testing.T) {
	addenda99 := NewAddenda99()
	addenda99.IATPaymentAmount("0000100000")
	addenda99.IATAddendaInformation("Authorization Revoked")

	if got := addenda99.IATPaymentAmountField(); got != 100000 {
		t.Fatalf("IATPaymentAmountField = %d, want 100000", got)
	}
	got := addenda99.IATAddendaInformationField()
	if strings.TrimSpace(got) != "Authorization Revoked" {
		t.Errorf("IATAddendaInformationField = %q, want %q", got, "Authorization Revoked")
	}
}

func TestFinding03_IATAddendaInformationFieldFromFile(t *testing.T) {
	file, err := ReadFile(filepath.Join("test", "testdata", "iat-addenda99.ach"))
	if err != nil {
		t.Fatal(err)
	}
	if len(file.IATBatches) == 0 || len(file.IATBatches[0].Entries) == 0 {
		t.Fatal("test setup: expected an IAT return entry")
	}
	addenda99 := file.IATBatches[0].Entries[0].Addenda99
	if addenda99 == nil {
		t.Fatal("test setup: expected Addenda99")
	}
	if !strings.HasPrefix(addenda99.AddendaInformation, "0000100000Authorization Revoked") {
		t.Fatalf("test setup: unexpected AddendaInformation %q", addenda99.AddendaInformation)
	}
	got := addenda99.IATAddendaInformationField()
	if strings.TrimSpace(got) != "Authorization Revoked" {
		t.Errorf("IATAddendaInformationField = %q, want %q", got, "Authorization Revoked")
	}
}
