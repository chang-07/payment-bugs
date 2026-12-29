package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The File Control Entry Hash is limited to the 10 least significant digits.
// ADV files must truncate it in the same way as non-ADV files do.
func TestFinding04_ADVFileControlEntryHashTruncated(t *testing.T) {
	file := NewFile()
	file.SetHeader(mockFileHeader())

	b1 := mockBatchADV(t)
	b2 := mockBatchADV(t)
	b1.GetADVControl().EntryHash = 9_000_000_000
	b2.GetADVControl().EntryHash = 9_000_000_000
	file.AddBatch(b1)
	file.AddBatch(b2)

	require.NoError(t, file.Create())
	require.Equal(t, 8_000_000_000, file.ADVControl.EntryHash)
	require.Len(t, file.ADVControl.String(), 94)
}
