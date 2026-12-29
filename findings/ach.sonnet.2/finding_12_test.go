package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Segmenting an IAT file into credit and debit files must not lose the batch header's
// Foreign Exchange Reference or Effective Entry Date.
func TestFinding12_SegmentFileKeepsIATBatchHeaderData(t *testing.T) {
	h := mockIATBatchHeaderFF()
	h.ServiceClassCode = MixedDebitsAndCredits
	h.ForeignExchangeIndicator = "FV"
	h.ForeignExchangeReferenceIndicator = 1
	h.ForeignExchangeReference = "123456"
	h.EffectiveEntryDate = "281231"

	batch := NewIATBatch(h)
	e1 := mockIATEntryDetailWithAddendas()
	e1.SetTraceNumber(h.ODFIIdentification, 1)
	e2 := mockIATEntryDetailWithAddendas()
	e2.TransactionCode = CheckingDebit
	e2.SetTraceNumber(h.ODFIIdentification, 2)
	batch.AddEntry(e1)
	batch.AddEntry(e2)

	file := NewFile()
	file.SetHeader(mockFileHeader())
	file.AddIATBatch(batch)
	require.NoError(t, file.IATBatches[0].Create())
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())

	credits, debits, err := file.SegmentFile(nil)
	require.NoError(t, err)
	require.Len(t, credits.IATBatches, 1)
	require.Len(t, debits.IATBatches, 1)

	for _, seg := range []*File{credits, debits} {
		got := seg.IATBatches[0].Header
		require.Equal(t, "123456", got.ForeignExchangeReference)
		require.Equal(t, "281231", got.EffectiveEntryDate)
	}
}
