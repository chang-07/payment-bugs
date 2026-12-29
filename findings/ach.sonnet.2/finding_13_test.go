package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func finding13File(t *testing.T, effectiveEntryDate string, seq int) *File {
	t.Helper()
	h := mockIATBatchHeaderFF()
	h.EffectiveEntryDate = effectiveEntryDate
	batch := NewIATBatch(h)
	e := mockIATEntryDetailWithAddendas()
	e.SetTraceNumber(h.ODFIIdentification, seq)
	batch.AddEntry(e)
	require.NoError(t, batch.Create())

	file := NewFile()
	file.SetHeader(mockFileHeader())
	file.AddIATBatch(batch)
	require.NoError(t, file.Create())
	return file
}

// IAT batches with different Effective Entry Dates settle on different days and must not
// be merged into a single batch (which would move one of them to the other's date).
func TestFinding13_MergeKeepsIATEffectiveEntryDates(t *testing.T) {
	a := finding13File(t, "281230", 1)
	b := finding13File(t, "281231", 2)

	out, err := MergeFiles([]*File{a, b})
	require.NoError(t, err)

	dates := map[string]int{}
	for _, f := range out {
		for _, batch := range f.IATBatches {
			dates[batch.Header.EffectiveEntryDate] += len(batch.Entries)
		}
	}
	require.Equal(t, map[string]int{"281230": 1, "281231": 1}, dates)
}
