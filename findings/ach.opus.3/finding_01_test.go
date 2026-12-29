package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TRC/XCK Item Research Number is characters 7-22 of IndividualName.
// ItemResearchNumber() must return exactly what SetItemResearchNumber stored.
func TestFinding01_ItemResearchNumberOffset(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("CHECK1")
	ed.SetItemResearchNumber("1234567890123456")

	require.Equal(t, "CHECK1", ed.ProcessControlField())
	require.Equal(t, "1234567890123456", ed.ItemResearchNumber())
}

func TestFinding01_ItemResearchNumberShort(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("CHECK1")
	ed.SetItemResearchNumber("7")

	// A single character research number must not be lost
	require.Equal(t, "7", ed.ItemResearchNumber())
}
