package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The ADV File Control Entry Hash is 10 digits. When the sum of batch hashes is
// larger, File.Create must keep only the 10 least significant digits, so that
// File.Validate accepts the file it just built.
func TestFinding05_ADVFileEntryHashTruncated(t *testing.T) {
	f := NewFile()
	f.SetHeader(mockFileHeader())
	for k := 0; k < 2; k++ {
		b := NewBatchADV(mockBatchADVHeader())
		for i := 0; i < 70; i++ {
			e := mockADVEntryDetail()
			e.SetRDFI("999999992")
			b.AddADVEntry(e)
		}
		require.NoError(t, b.Create())
		f.AddBatch(b)
	}
	require.NoError(t, f.Create())

	require.Less(t, f.ADVControl.EntryHash, 10_000_000_000)
	require.Equal(t, 3999999860, f.ADVControl.EntryHash)
	require.NoError(t, f.Validate())
}
