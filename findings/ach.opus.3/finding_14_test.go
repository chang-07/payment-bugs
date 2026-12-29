package ach

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

// An Addenda98 (NOC) record with data in positions 65-70 (IAT corrected data)
// must still be written as exactly 94 characters, the same as it was read.
func TestFinding14_Addenda98IATCorrectedDataLength(t *testing.T) {
	line := "7" + "98" + "C02" + "121042880000001" + strings.Repeat(" ", 6) + "12104288" +
		"231380104" + strings.Repeat(" ", 20) + "ABCDEF" + strings.Repeat(" ", 9) + "121042880000001"
	require.Equal(t, 94, utf8.RuneCountInString(line))

	a := NewAddenda98()
	a.Parse(line)
	out := a.String()
	require.Equal(t, 94, utf8.RuneCountInString(out))
	require.Equal(t, line, out)
}
