package ach

import (
	"path/filepath"
	"testing"
)

// Columns 77 and 78 of an IAT entry detail hold the OFAC screening indicators that the
// gateway operator and a third party set ("0" = no match, "1" = possible match). Parsing a
// record must keep these values.
func TestFinding17_IATEntryDetailParseKeepsOFACScreeningIndicators(t *testing.T) {
	file, err := ReadFile(filepath.Join("test", "testdata", "iat-debit.ach"))
	if err != nil {
		t.Fatal(err)
	}
	if len(file.IATBatches) != 1 || len(file.IATBatches[0].Entries) == 0 {
		t.Fatal("test setup: expected one IAT batch with entries")
	}

	entry := file.IATBatches[0].Entries[0]
	entry.OFACScreeningIndicator = "1"
	entry.SecondaryOFACScreeningIndicator = "0"

	line := entry.String()
	if len(line) != 94 {
		t.Fatalf("test setup: line is %d characters", len(line))
	}
	if line[76:78] != "10" {
		t.Fatalf("test setup: columns 77-78 = %q, want %q", line[76:78], "10")
	}

	parsed := NewIATEntryDetail()
	parsed.Parse(line)
	if parsed.TraceNumber != entry.TraceNumber {
		t.Fatalf("test setup: TraceNumber = %q, want %q", parsed.TraceNumber, entry.TraceNumber)
	}

	if parsed.OFACScreeningIndicator != "1" {
		t.Errorf("OFACScreeningIndicator = %q after Parse, want %q", parsed.OFACScreeningIndicator, "1")
	}
	if parsed.SecondaryOFACScreeningIndicator != "0" {
		t.Errorf("SecondaryOFACScreeningIndicator = %q after Parse, want %q", parsed.SecondaryOFACScreeningIndicator, "0")
	}
	if got := parsed.String(); got != line {
		t.Errorf("record changed after Parse and String:\n got %q\nwant %q", got, line)
	}
}
