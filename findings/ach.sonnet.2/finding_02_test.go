package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The Item Research Number is written right after the 6 character Process Control Field,
// so the getter must read it back from the same place.
func TestFinding02_ItemResearchNumberRoundTrip(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("PROC01")
	ed.SetItemResearchNumber("1234567890123456")

	require.Equal(t, "PROC01", ed.ProcessControlField())
	require.Equal(t, "1234567890123456", ed.ItemResearchNumber())

	// a one character research number is still present
	ed2 := NewEntryDetail()
	ed2.SetProcessControlField("PROC01")
	ed2.SetItemResearchNumber("7")
	require.Equal(t, "7", ed2.ItemResearchNumber())
}
