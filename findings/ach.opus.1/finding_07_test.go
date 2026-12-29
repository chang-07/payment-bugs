package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func finding07File(t *testing.T, opts *ValidateOpts, startTrace int) *File {
	t.Helper()

	fh := staticFileHeader()
	fh.ImmediateDestination = "123456789" // fails checksum, allowed by opts

	bh := mockBatchPPDHeader()
	batch := NewBatchPPD(bh)
	batch.SetValidation(opts)
	for i := 0; i < 5; i++ {
		ed := mockPPDEntryDetail()
		ed.SetTraceNumber(bh.ODFIIdentification, startTrace+i)
		batch.AddEntry(ed)
	}
	require.NoError(t, batch.Create())

	file := NewFile()
	file.SetHeader(fh)
	file.SetValidation(opts)
	file.AddBatch(batch)
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())
	return file
}

// Every file produced by MergeFilesWith (including overflow files created
// when MaxLines is reached) must keep the ValidateOpts of its inputs.
func TestFinding07_MergeOverflowKeepsValidateOpts(t *testing.T) {
	opts := &ValidateOpts{BypassDestinationValidation: true}

	f1 := finding07File(t, opts, 1)
	f2 := finding07File(t, opts, 100)

	merged, err := MergeFilesWith([]*File{f1, f2}, Conditions{MaxLines: 10})
	require.NoError(t, err)
	require.Greater(t, len(merged), 1, "precondition: merge must overflow into several files")

	total := 0
	for i := range merged {
		require.NotNil(t, merged[i].GetValidation(), "file %d lost ValidateOpts", i)
		require.True(t, merged[i].GetValidation().BypassDestinationValidation, "file %d", i)
		require.NoError(t, merged[i].Validate(), "file %d", i)
		for _, b := range merged[i].Batches {
			total += len(b.GetEntries())
		}
	}
	require.Equal(t, 10, total)
}
