package ach

import (
	"testing"
)

func TestFinding14_IATEntryDetailParsePreservesOFACIndicators(t *testing.T) {
	orig := NewIATEntryDetail()
	orig.TransactionCode = CheckingCredit
	orig.SetRDFI("231380104")
	orig.AddendaRecords = 7
	orig.DFIAccountNumber = "123456789"
	orig.Amount = 10000
	orig.OFACScreeningIndicator = "1"
	orig.SecondaryOFACScreeningIndicator = "0"
	orig.AddendaRecordIndicator = 1
	orig.SetTraceNumber("12104288", 1)

	line := orig.String()
	parsed := NewIATEntryDetail()
	parsed.Parse(line)

	if parsed.OFACScreeningIndicator != "1" {
		t.Errorf("OFACScreeningIndicator = %q, want %q", parsed.OFACScreeningIndicator, "1")
	}
	if parsed.SecondaryOFACScreeningIndicator != "0" {
		t.Errorf("SecondaryOFACScreeningIndicator = %q, want %q", parsed.SecondaryOFACScreeningIndicator, "0")
	}
}
