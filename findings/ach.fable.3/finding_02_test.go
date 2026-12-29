package ach

import (
	"testing"
)

// Every NACHA record is exactly 94 characters. An IAT Notification of Change
// uses positions 36-70 for the corrected data (35 characters) followed by a
// shorter reserved field, and the trace number is always in positions 80-94.
func TestFinding02_Addenda98WithIATCorrectedDataIs94Characters(t *testing.T) {
	line := "798C01091012980000088      091012981918171614                   ABCDEF         091012980000088"
	if len(line) != 94 {
		t.Fatalf("test setup: line is %d characters", len(line))
	}

	addenda98 := NewAddenda98()
	addenda98.Parse(line)

	if addenda98.TraceNumber != "091012980000088" {
		t.Fatalf("TraceNumber=%q after Parse", addenda98.TraceNumber)
	}

	out := addenda98.String()
	if len(out) != 94 {
		t.Fatalf("Addenda98.String() is %d characters, want 94: %q", len(out), out)
	}
	if got := out[79:94]; got != "091012980000088" {
		t.Errorf("trace number in positions 80-94 is %q, want %q", got, "091012980000088")
	}
	if got, want := out[35:70], line[35:70]; got != want {
		t.Errorf("corrected data in positions 36-70 is %q, want %q", got, want)
	}
}
