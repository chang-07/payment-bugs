package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The file control Entry Hash is limited to its 10 digits (least significant digits kept),
// the same as it is for non-ADV files and when the hash is validated.
func TestFinding08_ADVFileEntryHashTruncated(t *testing.T) {
	file := mockFileADV(t)
	b1 := mockBatchADV(t)
	b2 := mockBatchADV(t)
	b1.GetADVControl().EntryHash = 9999999999
	b2.GetADVControl().EntryHash = 9999999999
	file.Batches = []Batcher{b1, b2}
	require.NoError(t, file.Create())

	require.Equal(t, 9999999998, file.ADVControl.EntryHash)
	require.Equal(t, file.ADVControl.EntryHash, file.calculateEntryHash(true))
	require.NoError(t, file.isEntryHash(true))
}
