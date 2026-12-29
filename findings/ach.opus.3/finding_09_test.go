package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// When MergeFiles splits the merged entries into several files (MaxLines),
// every output file must keep the ValidateOpts of the input files, not only the first.
func TestFinding09_MergeOverflowKeepsValidateOpts(t *testing.T) {
	b := NewBatchPPD(mockBatchPPDHeader())
	for i := 1; i <= 3; i++ {
		e := mockPPDEntryDetail()
		e.SetTraceNumber("12104288", i)
		b.AddEntry(e)
	}
	require.NoError(t, b.Create())

	f := NewFile()
	f.SetHeader(mockFileHeader())
	f.AddBatch(b)
	require.NoError(t, f.Create())
	f.SetValidation(&ValidateOpts{CustomReturnCodes: true})

	out, err := MergeFilesWith([]*File{f}, Conditions{MaxLines: 5})
	require.NoError(t, err)
	require.Len(t, out, 3)

	for i := range out {
		opts := out[i].GetValidation()
		require.NotNil(t, opts, "file %d lost its ValidateOpts", i)
		require.True(t, opts.CustomReturnCodes, "file %d", i)
	}
}
