package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding12_FlattenDoesNotMutateOriginalFile(t *testing.T) {
	makeBatch := func(companyName string, batchNum, traceSeq int) *BatchPPD {
		bh := NewBatchHeader()
		bh.ServiceClassCode = CreditsOnly
		bh.CompanyName = companyName
		bh.CompanyIdentification = "123456789"
		bh.StandardEntryClassCode = PPD
		bh.CompanyEntryDescription = "PAYROLL"
		bh.EffectiveEntryDate = "250115"
		bh.ODFIIdentification = "12104288"
		bh.BatchNumber = batchNum

		ed := NewEntryDetail()
		ed.TransactionCode = CheckingCredit
		ed.SetRDFI("231380104")
		ed.DFIAccountNumber = "123456789"
		ed.Amount = 10000
		ed.IndividualName = "Jane Doe"
		ed.SetTraceNumber(bh.ODFIIdentification, traceSeq)

		b := NewBatchPPD(bh)
		b.AddEntry(ed)
		require.NoError(t, b.Create())
		return b
	}

	orig := NewFile()
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "250114"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Dest Bank"
	fh.ImmediateOriginName = "Origin Bank"
	orig.SetHeader(fh)

	// Batches 1 and 2 have matching headers (merged by Flatten); batch 3 is distinct.
	orig.AddBatch(makeBatch("Company A", 1, 1))
	orig.AddBatch(makeBatch("Company A", 2, 2))
	orig.AddBatch(makeBatch("Company B", 3, 3))
	require.NoError(t, orig.Create())
	require.NoError(t, orig.Validate())

	flattened, err := Flatten(orig)
	require.NoError(t, err)
	require.Len(t, flattened.Batches, 2)

	// Flattening must not corrupt the original file's BatchHeaders or break its validation.
	require.Equal(t, 3, orig.Batches[2].GetHeader().BatchNumber)
	require.NoError(t, orig.Validate())
}
