package ach

import (
	"testing"
	"unicode/utf8"
)

func TestFinding02_Addenda98IATCorrectedDataStringLength(t *testing.T) {
	// 94-character IAT Addenda98 record with corrected data extending into positions 65-70 (35 chars total)
	// Pos 1: "7" (1)
	// Pos 2-3: "98" (2)
	// Pos 4-6: "C01" (3)
	// Pos 7-21: "121042880000001" (15)
	// Pos 22-27: "      " (6)
	// Pos 28-35: "23138010" (8)
	// Pos 36-70: "12345678901234567890123456789012345" (35 chars: 29 + 6 IAT extended)
	// Pos 71-79: "         " (9 reserved spaces)
	// Pos 80-94: "121042880000002" (15)
	line := "798C01121042880000001      2313801012345678901234567890123456789012345         121042880000002"
	if utf8.RuneCountInString(line) != RecordLength {
		t.Fatalf("test fixture must be %d chars, got %d", RecordLength, utf8.RuneCountInString(line))
	}

	a := NewAddenda98()
	a.Parse(line)
	if err := a.Validate(); err != nil {
		t.Fatalf("parsed Addenda98 should be valid: %v", err)
	}

	got := a.String()
	if n := utf8.RuneCountInString(got); n != RecordLength {
		t.Errorf("Addenda98.String() length = %d, want %d (got %q)", n, RecordLength, got)
	}
	if got != line {
		t.Errorf("Addenda98.String() round-trip mismatch:\nwant: %q\ngot:  %q", line, got)
	}
}
