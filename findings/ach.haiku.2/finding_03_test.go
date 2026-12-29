package ach

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Finding 03: File.Reversal reverses a LoanDebit (55) into a LoanCredit (52) but
// marks the batch as having debits instead of credits. Reversing a reversal of a
// loan credit therefore leaves a credit entry in a DebitsOnly batch.
func TestFinding03_DoubleReversalLoanCreditKeepsServiceClass(t *testing.T) {
	file, err := ReadFile(filepath.Join("test", "testdata", "loan-credit.ach"))
	require.NoError(t, err)
	require.NoError(t, file.Validate())

	require.NoError(t, file.Reversal(time.Now().In(time.UTC)))
	require.NoError(t, file.Reversal(time.Now().In(time.UTC)))

	b1 := file.Batches[0]
	require.Equal(t, LoanCredit, b1.GetEntries()[0].TransactionCode)
	require.Equal(t, CreditsOnly, b1.GetHeader().ServiceClassCode)
	require.NoError(t, file.Validate())
}
