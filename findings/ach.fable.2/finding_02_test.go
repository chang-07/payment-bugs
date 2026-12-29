package ach

import "testing"

// Every ACH record is exactly 94 characters. An IAT Notification of Change addenda whose
// corrected data extends into columns 65-70 must still be written as a 94 character record
// with the trace number in columns 80-94.
func TestFinding02_Addenda98WithIATCorrectedDataIs94Characters(t *testing.T) {
	line := "798C07123456780000001      345678919876543205421                    32         345678910963842"
	if len(line) != 94 {
		t.Fatalf("test setup: line is %d characters", len(line))
	}

	addenda98 := NewAddenda98()
	addenda98.Parse(line)
	if addenda98.TraceNumber != "345678910963842" {
		t.Fatalf("test setup: TraceNumber = %q", addenda98.TraceNumber)
	}

	out := addenda98.String()
	if len(out) != 94 {
		t.Fatalf("Addenda98.String() is %d characters, want 94: %q", len(out), out)
	}
	if got := out[79:94]; got != "345678910963842" {
		t.Errorf("columns 80-94 = %q, want the trace number 345678910963842", got)
	}

	// The written record must read back to the same values.
	again := NewAddenda98()
	again.Parse(out)
	if again.TraceNumber != addenda98.TraceNumber {
		t.Errorf("TraceNumber after round trip = %q, want %q", again.TraceNumber, addenda98.TraceNumber)
	}
	if again.OriginalDFI != addenda98.OriginalDFI {
		t.Errorf("OriginalDFI after round trip = %q, want %q", again.OriginalDFI, addenda98.OriginalDFI)
	}
}
