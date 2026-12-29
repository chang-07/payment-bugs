package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Segmenting a mixed IAT batch into credit and debit files must keep the batch header's
// effective entry date and foreign exchange reference.
func TestFinding11_SegmentFileIATBatchHeaderKeepsFields(t *testing.T) {
	file, err := ReadFile("test/testdata/iat-mixedDebitCredit.ach")
	require.NoError(t, err)
	require.Len(t, file.IATBatches, 1)
	require.Equal(t, MixedDebitsAndCredits, file.IATBatches[0].Header.ServiceClassCode)
	require.Equal(t, "190808", file.IATBatches[0].Header.EffectiveEntryDate)

	credits, debits, err := file.SegmentFile(nil)
	require.NoError(t, err)
	require.Len(t, credits.IATBatches, 1)
	require.Len(t, debits.IATBatches, 1)

	require.Equal(t, "190808", credits.IATBatches[0].Header.EffectiveEntryDate)
	require.Equal(t, "190808", debits.IATBatches[0].Header.EffectiveEntryDate)
	require.Equal(t, "190808", credits.IATBatches[0].Header.String()[69:75])
}

func TestFinding11_SegmentFileIATBatchHeaderKeepsForeignExchangeReference(t *testing.T) {
	file, err := ReadFile("test/testdata/iat-mixedDebitCredit.ach")
	require.NoError(t, err)

	hdr := file.IATBatches[0].Header
	hdr.ForeignExchangeReferenceIndicator = 2
	hdr.ForeignExchangeReference = "FXREF0000000001"

	credits, debits, err := file.SegmentFile(nil)
	require.NoError(t, err)
	require.Equal(t, "FXREF0000000001", credits.IATBatches[0].Header.ForeignExchangeReference)
	require.Equal(t, "FXREF0000000001", debits.IATBatches[0].Header.ForeignExchangeReference)
}
