package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// When MergeFilesWith splits the merged output into several files (because of
// MaxLines), every output file must carry the ValidateOpts of the input files,
// not only the first one.
func TestFinding09_MergeOverflowFilesKeepValidateOpts(t *testing.T) {
	opts := &ValidateOpts{BypassDestinationValidation: true}

	bh := NewBatchHeader()
	bh.ServiceClassCode = CreditsOnly
	bh.StandardEntryClassCode = PPD
	bh.CompanyName = "ACME Corporation"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = "PAYROLL"
	bh.EffectiveEntryDate = "260115"
	bh.ODFIIdentification = "12104288"

	batch := NewBatchPPD(bh)
	batch.SetValidation(opts)
	for i := 1; i <= 3; i++ {
		ed := NewEntryDetail()
		ed.TransactionCode = CheckingCredit
		ed.SetRDFI("231380104")
		ed.DFIAccountNumber = "123456789"
		ed.Amount = 1000 * i
		ed.IndividualName = "Wade Arnold"
		ed.SetTraceNumber(bh.ODFIIdentification, i)
		batch.AddEntry(ed)
	}
	require.NoError(t, batch.Create())

	file := NewFile()
	fh := NewFileHeader()
	fh.ImmediateDestination = "123456789" // not a valid ABA, allowed by BypassDestinationValidation
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260114"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	file.SetHeader(fh)
	file.SetValidation(opts)
	file.AddBatch(batch)
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())

	// 5 lines: FileHeader, BatchHeader, one Entry, BatchControl, FileControl
	merged, err := MergeFilesWith([]*File{file}, Conditions{MaxLines: 5})
	require.NoError(t, err)
	require.Len(t, merged, 3)

	for i := range merged {
		require.NotNil(t, merged[i].GetValidation(), "merged[%d]", i)
		require.True(t, merged[i].GetValidation().BypassDestinationValidation, "merged[%d]", i)
		require.NoError(t, merged[i].Validate(), "merged[%d]", i)
	}
}
