package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TRC / XCK entries store Process Control Field in positions 1-6 and the
// Item Research Number in positions 7-22 of the Individual Name field.
// ItemResearchNumber must return exactly what SetItemResearchNumber stored.
func TestFinding01_ItemResearchNumberRoundTrip(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("CHECK1")
	ed.SetItemResearchNumber("ABCDEFGHIJKLMNOP")

	require.Equal(t, "CHECK1", ed.ProcessControlField())
	require.Equal(t, "ABCDEFGHIJKLMNOP", ed.ItemResearchNumber())
}

func TestFinding01_ItemResearchNumberFromParsedRecord(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetSECCode(TRC)
	// IndividualName (positions 55-76) = "CHECK1" + "1827264         "
	ed.IndividualName = "CHECK11827264         "
	require.Equal(t, "1827264", ed.ItemResearchNumber())
}
