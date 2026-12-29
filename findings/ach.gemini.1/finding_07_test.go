package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 07: EntryDetail.ItemResearchNumber starts reading at rune index 7 instead
// of 6, dropping the first character of TRC/XCK Item Research Numbers and causing
// BatchTRC/BatchXCK to reject valid 1-character research numbers.
func TestFinding07_ItemResearchNumberOffByOne(t *testing.T) {
	ed := NewEntryDetail()
	ed.SetProcessControlField("123456")
	ed.SetItemResearchNumber("A123456789012345")

	require.Equal(t, "123456", ed.ProcessControlField())
	require.Equal(t, "A123456789012345", ed.ItemResearchNumber())

	// A valid 1-character Item Research Number at position 7 (index 6) must not be treated as empty.
	batch := NewBatchTRC(mockBatchTRCHeader())
	trcEntry := mockTRCEntryDetail()
	trcEntry.SetProcessControlField("CHECK1")
	trcEntry.SetItemResearchNumber("9")
	batch.AddEntry(trcEntry)

	require.Equal(t, "9", trcEntry.ItemResearchNumber())
	require.NoError(t, batch.Create())
}
