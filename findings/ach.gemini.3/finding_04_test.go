package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding04_Addenda98StringIATLength(t *testing.T) {
	// NACHA IAT Addenda98 uses positions 36-70 (35 chars) for CorrectedData and
	// positions 71-79 (9 chars) as reserved spaces, for a total record length of 94.
	// Pos:  1   2-3 4-6 7-21            22-27  28-35    36-64                         65-70  71-79     80-94
	line := "7" + "98" + "C01" + "121042880000001" + "      " + "23138010" + "12345678901234567890123456789" + "ABCDEF" + "         " + "121042880000002"
	require.Len(t, line, 94)

	a98 := NewAddenda98()
	a98.Parse(line)
	require.NoError(t, a98.Validate())

	out := a98.String()
	require.Len(t, out, 94)
	require.Equal(t, line, out)
}
