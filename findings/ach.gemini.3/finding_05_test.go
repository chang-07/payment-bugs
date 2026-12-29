package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding05_SetContestedAddendaInformationDishonoredReasonCode(t *testing.T) {
	a99 := NewAddenda99()
	a99.SetContestedAddendaInformation(
		"001",
		"121042880000001",
		"002",
		"R01",
		"121042880000002",
		"003",
		"R68",
	)

	require.Len(t, a99.AddendaInformation, 44)
	// Return reason code (positions 22-23 of AddendaInformation, 0-indexed 21:23) drops "R".
	require.Equal(t, "01", a99.AddendaInformation[21:23])
	// Dishonored return reason code (positions 42-43 of AddendaInformation, 0-indexed 41:43)
	// must also drop the leading "R" so "R68" is encoded as "68", not truncated to "R6".
	require.Equal(t, "68", a99.AddendaInformation[41:43])
}
