package ach

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Reversing a LoanDebit (55) turns it into a LoanCredit (52). The reversed batch
// therefore only holds credits and must be marked CreditsOnly (220), not DebitsOnly.
func TestFinding03_ReversalLoanDebitIsCredit(t *testing.T) {
	bh := mockBatchPPDHeader()
	bh.ServiceClassCode = DebitsOnly
	b := NewBatchPPD(bh)

	e := mockPPDEntryDetail()
	e.TransactionCode = LoanDebit
	e.Amount = 5000
	b.AddEntry(e)
	require.NoError(t, b.Create())

	f := NewFile()
	f.SetHeader(mockFileHeader())
	f.AddBatch(b)
	require.NoError(t, f.Create())
	require.NoError(t, f.Validate())

	require.NoError(t, f.Reversal(time.Now()))

	entry := f.Batches[0].GetEntries()[0]
	require.Equal(t, LoanCredit, entry.TransactionCode)
	require.Equal(t, CreditsOnly, f.Batches[0].GetHeader().ServiceClassCode)
	require.Equal(t, CreditsOnly, f.Batches[0].GetControl().ServiceClassCode)
	require.NoError(t, f.Validate())
}
