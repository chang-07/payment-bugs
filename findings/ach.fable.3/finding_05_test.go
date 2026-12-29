package ach

import (
	"testing"
)

// Positions 77 and 78 of an IAT entry detail record carry the Gateway Operator
// OFAC Screening Indicator and the Secondary OFAC Screening Indicator.
// Reading a record must keep the values that were written.
func TestFinding05_IATEntryDetailParseKeepsOFACIndicators(t *testing.T) {
	entry := NewIATEntryDetail()
	entry.TransactionCode = CheckingCredit
	entry.SetRDFI("121042882")
	entry.AddendaRecords = 7
	entry.DFIAccountNumber = "123456789"
	entry.Amount = 100000
	entry.OFACScreeningIndicator = "1"
	entry.SecondaryOFACScreeningIndicator = "0"
	entry.SetTraceNumber("23138010", 1)

	line := entry.String()
	if len(line) != 94 {
		t.Fatalf("IATEntryDetail.String() is %d characters", len(line))
	}
	if line[76:78] != "10" {
		t.Fatalf("OFAC indicators written as %q, want %q", line[76:78], "10")
	}

	parsed := NewIATEntryDetail()
	parsed.Parse(line)

	if parsed.Amount != 100000 || parsed.DFIAccountNumber != "123456789" {
		t.Fatalf("unexpected parse result: %#v", parsed)
	}
	if parsed.OFACScreeningIndicator != "1" {
		t.Errorf("OFACScreeningIndicator=%q after Parse, want %q", parsed.OFACScreeningIndicator, "1")
	}
	if parsed.SecondaryOFACScreeningIndicator != "0" {
		t.Errorf("SecondaryOFACScreeningIndicator=%q after Parse, want %q", parsed.SecondaryOFACScreeningIndicator, "0")
	}
	if got := parsed.String(); got != line {
		t.Errorf("record changed by Parse/String:\n got %q\nwant %q", got, line)
	}
}
