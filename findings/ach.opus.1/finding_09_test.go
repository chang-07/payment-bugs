package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// SegmentFile splits a mixed IAT batch into credit and debit batches. The
// new batch headers must keep the Effective Entry Date of the original
// batch, otherwise the segmented entries lose their settlement date.
func TestFinding09_SegmentFileIATKeepsEffectiveEntryDate(t *testing.T) {
	bh := mockIATBatchHeaderFF()
	bh.ServiceClassCode = MixedDebitsAndCredits
	bh.EffectiveEntryDate = "260105"

	credit := mockIATEntryDetailWithAddendas()
	credit.TransactionCode = CheckingCredit
	credit.SetTraceNumber(bh.ODFIIdentification, 1)

	debit := mockIATEntryDetailWithAddendas()
	debit.TransactionCode = CheckingDebit
	debit.SetTraceNumber(bh.ODFIIdentification, 2)

	batch := NewIATBatch(bh)
	batch.AddEntry(credit)
	batch.AddEntry(debit)
	require.NoError(t, batch.Create())

	file := NewFile()
	file.SetHeader(staticFileHeader())
	file.AddIATBatch(batch)
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())

	creditFile, debitFile, err := file.SegmentFile(NewSegmentFileConfiguration())
	require.NoError(t, err)

	require.Len(t, creditFile.IATBatches, 1)
	require.Len(t, debitFile.IATBatches, 1)
	require.Equal(t, "260105", creditFile.IATBatches[0].GetHeader().EffectiveEntryDate)
	require.Equal(t, "260105", debitFile.IATBatches[0].GetHeader().EffectiveEntryDate)
}
