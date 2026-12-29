package ach

import (
	"strings"
	"testing"
)

// An Addenda98 (Notification of Change) for an IAT entry uses 35 characters of
// corrected data (positions 36-70). The record must still be 94 characters.
func TestFinding02_Addenda98WithIATCorrectedDataIs94Characters(t *testing.T) {
	const trace = "091012980000088"
	corrected := "1918171614ABCDEFGHIJKLMNOPQRSTUVWXY" // 35 characters
	if len(corrected) != 35 {
		t.Fatalf("bad test setup: corrected data is %d chars", len(corrected))
	}
	line := "798" + "C01" + "121042880000001" + "      " + "12104288" + corrected + strings.Repeat(" ", 9) + trace
	if len(line) != 94 {
		t.Fatalf("bad test setup: line is %d chars", len(line))
	}

	a := NewAddenda98()
	a.Parse(line)
	if a.ChangeCode != "C01" || a.TraceNumber != trace {
		t.Fatalf("unexpected parse result: %#v", a)
	}

	out := a.String()
	if len(out) != 94 {
		t.Errorf("Addenda98 record is %d characters, want 94: %q", len(out), out)
	}
	if !strings.HasSuffix(out, trace) {
		t.Errorf("trace number is not at the end of the record: %q", out)
	}
	if len(out) >= 94 && out[79:94] != trace {
		t.Errorf("trace number is not in positions 80-94: got %q", out[79:94])
	}
}
