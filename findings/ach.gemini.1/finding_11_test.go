package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 11: IATBatchHeader.Equal omits EffectiveEntryDate, ForeignExchangeReference,
// ForeignExchangeReferenceIndicator, and IATIndicator, causing MergeFiles to merge
// IAT batches with different settlement dates or FX rates and silently lose them.
func TestFinding11_IATBatchHeaderEqualDistinguishesDateAndFXReference(t *testing.T) {
	makeIATFile := func(eed, fxRef string, seq int) *File {
		bh := mockIATBatchHeaderFF()
		bh.ForeignExchangeIndicator = "FV"
		bh.EffectiveEntryDate = eed
		bh.ForeignExchangeReferenceIndicator = 1
		bh.ForeignExchangeReference = fxRef

		ed := mockIATEntryDetail()
		ed.SetTraceNumber(bh.ODFIIdentification, seq)
		ed.Addenda10 = mockAddenda10()
		ed.Addenda11 = mockAddenda11()
		ed.Addenda12 = mockAddenda12()
		ed.Addenda13 = mockAddenda13()
		ed.Addenda14 = mockAddenda14()
		ed.Addenda15 = mockAddenda15()
		ed.Addenda16 = mockAddenda16()

		batch := NewIATBatch(bh)
		batch.AddEntry(ed)
		require.NoError(t, batch.Create())

		f := NewFile()
		f.SetHeader(mockFileHeader())
		f.AddIATBatch(batch)
		require.NoError(t, f.Create())
		return f
	}

	t.Run("different EffectiveEntryDate", func(t *testing.T) {
		f1 := makeIATFile("260105", "1.1000", 1)
		f2 := makeIATFile("260112", "1.1000", 2)

		require.False(t, f1.IATBatches[0].Header.Equal(f2.IATBatches[0].Header))

		merged, err := MergeFiles([]*File{f1, f2})
		require.NoError(t, err)
		require.Len(t, merged, 1)
		require.Len(t, merged[0].IATBatches, 2, "IAT batches with different EffectiveEntryDate must not be merged")
	})

	t.Run("different ForeignExchangeReference", func(t *testing.T) {
		f1 := makeIATFile("260105", "1.1000", 1)
		f2 := makeIATFile("260105", "1.2500", 2)

		require.False(t, f1.IATBatches[0].Header.Equal(f2.IATBatches[0].Header))

		merged, err := MergeFiles([]*File{f1, f2})
		require.NoError(t, err)
		require.Len(t, merged, 1)
		require.Len(t, merged[0].IATBatches, 2, "IAT batches with different ForeignExchangeReference must not be merged")
	})
}
