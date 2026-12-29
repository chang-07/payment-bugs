package ach

import (
	"strings"
	"testing"
)

// An IAT Notification of Change carries 35 characters of corrected data (36-70) followed by
// 9 reserved characters (71-79). Addenda98.String writes the 35 characters but then 15
// reserved spaces, so the record grows to 100 characters and shifts the trace number.
func TestFinding03IATAddenda98RoundTripKeeps94CharRecord(t *testing.T) {
	record := "7" + "98" + "C01" +
		"231380100000001" + // original trace number, 7-21
		"      " + // reserved, 22-27
		"12104288" + // original DFI identification, 28-35
		f03PadRight("89722-C3", 29) + // corrected data, 36-64
		f03PadRight("ABCDEF", 6) + // IAT corrected data, 65-70
		strings.Repeat(" ", 9) + // reserved, 71-79
		"121042880000001" // trace number, 80-94
	if len(record) != 94 {
		t.Fatalf("test fixture has length %d, want 94", len(record))
	}

	var addenda Addenda98
	addenda.Parse(record)
	out := addenda.String()

	if len(out) != 94 {
		t.Fatalf("String() length = %d, want 94: %q", len(out), out)
	}
	if out != record {
		t.Fatalf("String() = %q, want %q", out, record)
	}
}

func f03PadRight(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return s + strings.Repeat(" ", n-len(s))
}
