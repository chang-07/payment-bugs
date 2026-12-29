package ach

import (
	"testing"
)

func TestFinding04_Addenda99SetContestedStripsDishonoredRPrefix(t *testing.T) {
	a := NewAddenda99()
	a.ReturnCode = "R73"
	a.OriginalTrace = "121042880000001"
	a.OriginalDFI = "23138010"
	a.TraceNumber = "231380100000009"

	a.SetContestedAddendaInformation(
		"120",
		"231380100000002",
		"121",
		"R01",
		"121042880000003",
		"122",
		"R68",
	)

	parsed := NewAddenda99Contested()
	parsed.Parse(a.String())

	if parsed.ReturnReasonCode != "01" {
		t.Errorf("ReturnReasonCode = %q, want %q", parsed.ReturnReasonCode, "01")
	}
	if parsed.DishonoredReturnReasonCode != "68" {
		t.Errorf("DishonoredReturnReasonCode = %q, want %q", parsed.DishonoredReturnReasonCode, "68")
	}
}
