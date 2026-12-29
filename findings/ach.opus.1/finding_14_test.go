package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func finding14File(t *testing.T, effectiveDate string, trace int) *File {
	t.Helper()

	bh := mockIATBatchHeaderFF()
	bh.EffectiveEntryDate = effectiveDate

	ed := mockIATEntryDetailWithAddendas()
	ed.SetTraceNumber(bh.ODFIIdentification, trace)

	batch := NewIATBatch(bh)
	batch.AddEntry(ed)
	require.NoError(t, batch.Create())

	file := NewFile()
	file.SetHeader(staticFileHeader())
	file.AddIATBatch(batch)
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())
	return file
}

// IAT batches scheduled for different Effective Entry Dates must not be
// combined by MergeFiles; each entry must keep its own settlement date.
func TestFinding14_MergeKeepsIATEffectiveEntryDates(t *testing.T) {
	f1 := finding14File(t, "260105", 1)
	f2 := finding14File(t, "260112", 2)

	merged, err := MergeFiles([]*File{f1, f2})
	require.NoError(t, err)
	require.Len(t, merged, 1)

	dates := map[string]string{} // trace number -> effective entry date
	for _, b := range merged[0].IATBatches {
		for _, e := range b.Entries {
			dates[e.TraceNumber] = b.Header.EffectiveEntryDate
		}
	}
	require.Len(t, dates, 2)
	require.Equal(t, "260105", dates[f1.IATBatches[0].Entries[0].TraceNumber])
	require.Equal(t, "260112", dates[f2.IATBatches[0].Entries[0].TraceNumber])
}
