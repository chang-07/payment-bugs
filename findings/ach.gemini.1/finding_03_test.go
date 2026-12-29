package ach

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Finding 03: BatchCIE does not allow DebitsOnly / debit entries when IsReversal()
// is true, rejecting valid NACHA CIE reversal batches produced by File.Reversal.
func TestFinding03_BatchCIEReversalValidation(t *testing.T) {
	file := NewFile()
	file.SetHeader(mockFileHeader())
	file.AddBatch(mockBatchCIE(t))
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())

	err := file.Reversal(time.Date(2026, 1, 6, 12, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())
}
