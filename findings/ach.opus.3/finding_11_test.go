package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// An MTE forward entry requires an Addenda02. A batch without it must be
// rejected with an error, not crash the program.
func TestFinding11_MTEMissingAddenda02IsRejected(t *testing.T) {
	b := NewBatchMTE(mockBatchMTEHeader())
	e := mockMTEEntryDetail()
	e.Addenda02 = nil
	e.AddendaRecordIndicator = 0
	b.AddEntry(e)

	var err error
	require.NotPanics(t, func() {
		err = b.Create()
	})
	require.Error(t, err)

	var invalid []InvalidEntry
	require.NotPanics(t, func() {
		invalid = b.InvalidEntries()
	})
	require.NotEmpty(t, invalid)
}
