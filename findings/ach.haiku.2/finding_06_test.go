package ach

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 06: Addenda98.String writes a fixed 15-character reserved field after the
// corrected data. For IAT Notification of Change records the corrected data is
// 35 characters (36-70), followed by 9 reserved characters (71-79), so an IAT
// record with corrected data is written as 100 characters instead of 94.
func TestFinding06_Addenda98IATCorrectedDataRoundTrip(t *testing.T) {
	line := "798C01" + // record type, type code, change code
		"231380100000001" + // 7-21 original trace
		"      " + // 22-27 reserved
		"12104288" + // 28-35 original DFI
		"9722-C3" + strings.Repeat(" ", 22) + // 36-64 corrected data
		"ABCDEF" + // 65-70 IAT corrected data extension
		strings.Repeat(" ", 9) + // 71-79 reserved
		"121042880000001" // 80-94 trace number
	require.Len(t, line, 94)

	addenda := NewAddenda98()
	addenda.Parse(line)

	out := addenda.String()
	require.Len(t, out, 94)
	require.Equal(t, line, out)
}
