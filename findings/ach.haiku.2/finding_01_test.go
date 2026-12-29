package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 01: EntryDetail.ItemResearchNumber reads from the wrong offset.
// SetItemResearchNumber appends after the 6-character process control field,
// so the getter must read IndividualName starting at index 6, not 7.
func TestFinding01_ItemResearchNumberRoundTrip(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("CHECK1")
	ed.SetItemResearchNumber("1234567890123456")

	require.Equal(t, "CHECK1", ed.ProcessControlField())
	require.Equal(t, "1234567890123456", ed.ItemResearchNumber())
}
