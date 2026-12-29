package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 15: BatchMTE.InvalidEntries dereferences entry.Addenda02.TerminalState
// without checking entry.Addenda02 != nil, panicking instead of returning a
// validation error when a Forward MTE entry is missing Addenda02.
func TestFinding15_BatchMTEMissingAddenda02ReturnsErrorWithoutPanic(t *testing.T) {
	bh := mockBatchMTEHeader()
	ed := mockMTEEntryDetail()
	ed.Addenda02 = nil
	ed.AddendaRecordIndicator = 0

	batch := NewBatchMTE(bh)
	batch.AddEntry(ed)

	var err error
	require.NotPanics(t, func() {
		err = batch.Create()
	})
	require.Error(t, err)
}
