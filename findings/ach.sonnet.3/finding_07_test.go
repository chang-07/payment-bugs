package ach

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Reversing a loan debit (55) produces a loan credit (52), so the reversing batch must be credits only.
func TestFinding07_ReversalOfLoanDebitServiceClassCode(t *testing.T) {
	bh := mockBatchPPDHeader()
	bh.ServiceClassCode = DebitsOnly
	batch := NewBatchPPD(bh)
	entry := mockPPDEntryDetail()
	entry.TransactionCode = LoanDebit
	entry.Amount = 12345
	batch.AddEntry(entry)
	require.NoError(t, batch.Create())

	file := NewFile()
	file.SetHeader(mockFileHeader())
	file.AddBatch(batch)
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())

	require.NoError(t, file.Reversal(time.Now().In(time.UTC)))

	got := file.Batches[0]
	require.Equal(t, LoanCredit, got.GetEntries()[0].TransactionCode)
	require.Equal(t, CreditsOnly, got.GetHeader().ServiceClassCode)
	require.Equal(t, CreditsOnly, got.GetControl().ServiceClassCode)
	require.NoError(t, file.Validate())
}
