package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding16_MergeFilesWithPreservesValidateOptsOnOverflow(t *testing.T) {
	opts := &ValidateOpts{
		BypassOriginValidation: true,
	}

	makeFile := func(traceSeq int) *File {
		bh := NewBatchHeader()
		bh.ServiceClassCode = CreditsOnly
		bh.CompanyName = "Acme Corp"
		bh.CompanyIdentification = "123456789"
		bh.StandardEntryClassCode = PPD
		bh.CompanyEntryDescription = "PAYROLL"
		bh.EffectiveEntryDate = "250115"
		bh.ODFIIdentification = "12104288"

		ed := NewEntryDetail()
		ed.SetValidation(opts)
		ed.TransactionCode = CheckingCredit
		ed.SetRDFI("231380104")
		ed.DFIAccountNumber = "123456789"
		ed.Amount = 10000
		ed.IndividualName = "Jane Doe"
		ed.SetTraceNumber(bh.ODFIIdentification, traceSeq)

		b := NewBatchPPD(bh)
		b.SetValidation(opts)
		b.AddEntry(ed)
		require.NoError(t, b.Create())

		f := NewFile()
		fh := NewFileHeader()
		fh.ImmediateDestination = "231380104"
		fh.ImmediateOrigin = "000000000" // requires BypassOriginValidation
		fh.FileCreationDate = "250114"
		fh.FileCreationTime = "1200"
		fh.ImmediateDestinationName = "Dest Bank"
		fh.ImmediateOriginName = "Origin Bank"
		f.SetHeader(fh)
		f.SetValidation(opts)
		f.AddBatch(b)
		require.NoError(t, f.Create())
		return f
	}

	f1 := makeFile(1)
	f2 := makeFile(2)

	// MaxLines=5 fits 1 file header + 1 batch header + 1 entry + 1 batch control + 1 file control,
	// forcing the second entry into a new overflow output file that must retain ValidateOpts.
	merged, err := MergeFilesWith([]*File{f1, f2}, Conditions{MaxLines: 5})
	require.NoError(t, err)
	require.Len(t, merged, 2)
	require.NoError(t, merged[0].Validate())
	require.NoError(t, merged[1].Validate())
}
