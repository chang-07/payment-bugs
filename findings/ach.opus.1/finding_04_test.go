package ach

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Reversing a Loan Debit (55) produces a Loan Credit (52), so the reversed
// batch only contains credits and must be marked Credits Only (220).
func TestFinding04_ReversalOfLoanDebitIsCredit(t *testing.T) {
	bh := mockBatchPPDHeader()
	bh.ServiceClassCode = DebitsOnly

	entry := mockPPDEntryDetail()
	entry.TransactionCode = LoanDebit

	batch := NewBatchPPD(bh)
	batch.AddEntry(entry)
	require.NoError(t, batch.Create())

	file := NewFile()
	file.SetHeader(staticFileHeader())
	file.AddBatch(batch)
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())

	require.NoError(t, file.Reversal(time.Now().AddDate(0, 0, 1)))

	reversed := file.Batches[0]
	require.Equal(t, LoanCredit, reversed.GetEntries()[0].TransactionCode)
	require.Equal(t, CreditsOnly, reversed.GetHeader().ServiceClassCode)
	require.Equal(t, CreditsOnly, reversed.GetControl().ServiceClassCode)
	require.NoError(t, file.Validate())
}
