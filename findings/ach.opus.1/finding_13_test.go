package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// An MTE forward entry without its required Addenda02 record must be
// rejected with an error; validation must not panic.
func TestFinding13_MTEMissingAddenda02ReturnsError(t *testing.T) {
	entry := mockMTEEntryDetail()
	entry.Addenda02 = nil
	entry.AddendaRecordIndicator = 0

	batch := NewBatchMTE(mockBatchMTEHeader())
	batch.AddEntry(entry)

	var err error
	require.NotPanics(t, func() {
		err = batch.Create()
	})
	require.Error(t, err)

	var invalid []InvalidEntry
	require.NotPanics(t, func() {
		invalid = batch.InvalidEntries()
	})
	require.NotEmpty(t, invalid)
}
