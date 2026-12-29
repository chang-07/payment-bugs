package ach

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Reversing a loan debit makes it a loan credit, so the batch must become credits only.
func TestFinding05_ReversalLoanDebit(t *testing.T) {
	bh := mockBatchPPDHeader()
	bh.ServiceClassCode = DebitsOnly
	batch := NewBatchPPD(bh)
	ed := mockPPDEntryDetail()
	ed.TransactionCode = LoanDebit
	ed.SetTraceNumber(bh.ODFIIdentification, 1)
	batch.AddEntry(ed)
	require.NoError(t, batch.Create())

	file := NewFile()
	file.SetHeader(mockFilePPD(t).Header)
	file.AddBatch(batch)
	require.NoError(t, file.Create())

	require.NoError(t, file.Reversal(time.Now()))

	got := file.Batches[0].GetEntries()[0]
	require.Equal(t, LoanCredit, got.TransactionCode)
	require.Equal(t, CreditsOnly, file.Batches[0].GetHeader().ServiceClassCode)
	require.Equal(t, CreditsOnly, file.Batches[0].GetControl().ServiceClassCode)
}
