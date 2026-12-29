package ach

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// Segmenting a mixed IAT batch must keep the batch header data (for example the
// EffectiveEntryDate) on the new credit and debit batches.
func TestFinding04_SegmentFileKeepsIATEffectiveEntryDate(t *testing.T) {
	f, err := ReadFile(filepath.Join("test", "testdata", "iat-mixedDebitCredit.ach"))
	require.NoError(t, err)
	original := f.IATBatches[0].Header.EffectiveEntryDate
	require.Equal(t, "190808", original)

	creditFile, debitFile, err := f.SegmentFile(NewSegmentFileConfiguration())
	require.NoError(t, err)

	require.NotEmpty(t, creditFile.IATBatches)
	require.NotEmpty(t, debitFile.IATBatches)
	for _, b := range creditFile.IATBatches {
		require.Equal(t, original, b.Header.EffectiveEntryDate)
	}
	for _, b := range debitFile.IATBatches {
		require.Equal(t, original, b.Header.EffectiveEntryDate)
	}
}

func TestFinding04_SegmentFileKeepsIATForeignExchangeReference(t *testing.T) {
	bh := mockIATBatchHeaderFF()
	bh.ServiceClassCode = MixedDebitsAndCredits
	bh.ForeignExchangeIndicator = "FV"
	bh.ForeignExchangeReferenceIndicator = 1
	bh.ForeignExchangeReference = "1.2345"
	bh.EffectiveEntryDate = "251215"

	credit := mockIATEntryDetailWithAddendas()
	credit.TransactionCode = CheckingCredit
	debit := mockIATEntryDetailWithAddendas()
	debit.TransactionCode = CheckingDebit
	debit.TraceNumber = "231380100000002"

	b := NewIATBatch(bh)
	b.AddEntry(credit)
	b.AddEntry(debit)
	require.NoError(t, b.Create())

	f := NewFile()
	f.SetHeader(mockFileHeader())
	f.AddIATBatch(b)
	require.NoError(t, f.Create())
	require.NoError(t, f.Validate())

	creditFile, debitFile, err := f.SegmentFile(NewSegmentFileConfiguration())
	require.NoError(t, err)
	for _, out := range []*File{creditFile, debitFile} {
		require.Len(t, out.IATBatches, 1)
		h := out.IATBatches[0].Header
		require.Equal(t, "1.2345", h.ForeignExchangeReference)
		require.Equal(t, "251215", h.EffectiveEntryDate)
	}
}
