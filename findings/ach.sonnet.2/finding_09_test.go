package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Every file produced by a merge, including the ones created after hitting a MaxLines
// limit, keeps the ValidateOpts of the incoming files.
func TestFinding09_MergeOverflowFilesKeepValidateOpts(t *testing.T) {
	opts := &ValidateOpts{BypassDestinationValidation: true}

	fh := mockFileHeader()
	fh.ImmediateDestination = "123456789" // fails the routing number check digit
	file := NewFile()
	file.SetHeader(fh)
	file.SetValidation(opts)

	batch := NewBatchPPD(mockBatchPPDHeader())
	for i := 1; i <= 4; i++ {
		ed := mockPPDEntryDetail()
		ed.SetTraceNumber(batch.Header.ODFIIdentification, i)
		batch.AddEntry(ed)
	}
	require.NoError(t, batch.Create())
	file.AddBatch(batch)
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())

	out, err := MergeFilesWith([]*File{file}, Conditions{MaxLines: 6})
	require.NoError(t, err)
	require.Greater(t, len(out), 1)

	for i := range out {
		require.NotNil(t, out[i].GetValidation(), "file %d", i)
		require.NoError(t, out[i].Validate(), "file %d", i)
	}
}
