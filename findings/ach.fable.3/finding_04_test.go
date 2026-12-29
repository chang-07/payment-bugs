package ach

import (
	"testing"
)

// The addenda information of a contested dishonored return is laid out as:
//
//	original settlement date (3), return trace number (15), return settlement date (3),
//	return reason code (2), dishonored return trace number (15),
//	dishonored return settlement date (3), dishonored return reason code (2), reserved (1)
//
// Both reason codes are written without their leading "R".
func TestFinding04_SetContestedAddendaInformationDishonoredReasonCode(t *testing.T) {
	addenda99 := NewAddenda99()
	addenda99.SetContestedAddendaInformation(
		"123",             // original settlement date
		"121145300025120", // return trace number
		"117",             // return settlement date
		"R05",             // return reason code
		"121145300025121", // dishonored return trace number
		"118",             // dishonored return settlement date
		"R68",             // dishonored return reason code
	)

	info := addenda99.AddendaInformation
	if len(info) != 44 {
		t.Fatalf("AddendaInformation is %d characters, want 44: %q", len(info), info)
	}
	if got := info[21:23]; got != "05" {
		t.Fatalf("return reason code is %q, want %q", got, "05")
	}
	if got := info[23:38]; got != "121145300025121" {
		t.Fatalf("dishonored return trace number is %q", got)
	}
	if got := info[38:41]; got != "118" {
		t.Fatalf("dishonored return settlement date is %q", got)
	}
	if got := info[41:43]; got != "68" {
		t.Errorf("dishonored return reason code is %q, want %q (full field %q)", got, "68", info)
	}
}
