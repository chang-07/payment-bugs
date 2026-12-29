package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// An IAT NOC Addenda98 which carries the extra IAT corrected data must still be written as
// a 94 character record, and survive a parse/write round trip.
func TestFinding03_Addenda98IATRoundTrip(t *testing.T) {
	record := "798C01091000019999999      09100001" + "12345678901234567890123456789" + "IATDAT" + "         " + "091000010000001"
	require.Len(t, record, 94)

	a := NewAddenda98()
	a.Parse(record)
	require.Equal(t, "12345678901234567890123456789", a.CorrectedData)

	out := a.String()
	require.Len(t, out, 94)
	require.Equal(t, record, out)
}
