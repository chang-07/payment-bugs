package ach

import (
	"fmt"
	"strings"
	"testing"
)

// An IAT Correction Addenda98 record is 94 characters. Parse keeps the 6-character
// IAT corrected data at positions 65-70 and the 9 remaining reserved characters, but
// String writes the 35-character IAT corrected data plus a fresh 15-character reserved
// block, producing a 100-character record.
func TestFinding02IATAddenda98StringRoundTripsAs94Characters(t *testing.T) {
	record := "7" + "98" + "C01" +
		"123456789012345" +
		strings.Repeat(" ", 6) +
		"12345678" +
		fmt.Sprintf("%-29s", "ACCT123") +
		"ABCDEF" +
		strings.Repeat(" ", 9) +
		"000000000000001"
	if len(record) != 94 {
		t.Fatalf("test record length = %d, want 94", len(record))
	}

	var a Addenda98
	a.Parse(record)
	out := a.String()
	if len(out) != 94 {
		t.Fatalf("Addenda98.String() length = %d, want 94: %q", len(out), out)
	}
	if out != record {
		t.Fatalf("Addenda98.String() did not round-trip\n got: %q\nwant: %q", out, record)
	}
}
