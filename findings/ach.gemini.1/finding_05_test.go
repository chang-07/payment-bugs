package ach

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

// Finding 05: Addenda98.String writes 15 reserved spaces even when IAT
// iatCorrectedData (positions 65-70) is populated and CorrectedDataField returns
// 35 characters, producing a 100-character record instead of 94 characters.
func TestFinding05_Addenda98IATStringRecordLength(t *testing.T) {
	// 1(7) + 2(98) + 3(C01) + 15(OriginalTrace) + 6(Reserved) + 8(OriginalDFI) +
	// 29(CorrectedData) + 6(IAT extra corrected data pos 65-70) + 9(Reserved pos 71-79) + 15(TraceNumber) = 94
	line := "7" + "98" + "C01" + "121042880000001" + "      " + "12104288" +
		"12345678901234567890123456789" + "ABCDEF" + "         " + "231380100000001"
	require.Equal(t, 94, utf8.RuneCountInString(line))

	a := NewAddenda98()
	a.Parse(line)
	require.NoError(t, a.Validate())

	got := a.String()
	require.Equal(t, 94, utf8.RuneCountInString(got), "Addenda98 record must be 94 characters")
	require.Equal(t, line, got)
}
