package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TRC/XCK: Item Research Number occupies the 16 characters that follow the 6 character
// Process Control Field. The getter must return exactly what the setter stored.
func TestFinding01_ItemResearchNumberRoundTrip(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("CHECK1")
	ed.SetItemResearchNumber("ABCDEFGH12345678")
	require.Equal(t, "CHECK1", ed.ProcessControlField())
	require.Equal(t, "ABCDEFGH12345678", ed.ItemResearchNumber())
}
