package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A MTE entry without the mandatory Addenda02 must be rejected with an error, not a panic.
func TestFinding04_MTEMissingAddenda02(t *testing.T) {
	b := mockBatchMTE(t)
	require.NoError(t, b.Validate())

	b.Entries[0].Addenda02 = nil
	b.Entries[0].AddendaRecordIndicator = 0
	b.Control.EntryAddendaCount = 1

	require.NotPanics(t, func() {
		require.Error(t, b.Validate())
	})
}
