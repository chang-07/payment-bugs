package ach

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFinding20_BatchCIEReversalValidates(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = CreditsOnly
	bh.CompanyName = "Bill Pay Service"
	bh.CompanyIdentification = "123456789"
	bh.StandardEntryClassCode = CIE
	bh.CompanyEntryDescription = "BILLPAY"
	bh.EffectiveEntryDate = "250115"
	bh.ODFIIdentification = "12104288"

	ed := NewEntryDetail()
	ed.TransactionCode = CheckingCredit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "123456789"
	ed.Amount = 15000
	ed.IndividualName = "Utility Co"
	ed.IdentificationNumber = "ACCT98765"
	ed.SetTraceNumber(bh.ODFIIdentification, 1)

	batch := NewBatchCIE(bh)
	batch.AddEntry(ed)
	require.NoError(t, batch.Create())

	file := NewFile()
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "250114"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Dest Bank"
	fh.ImmediateOriginName = "Origin Bank"
	file.SetHeader(fh)
	file.AddBatch(batch)
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())

	// A CIE reversal converts credit entries to debits with ServiceClassCode=DebitsOnly
	// and CompanyEntryDescription="REVERSAL", and must pass validation.
	require.NoError(t, file.Reversal(time.Date(2025, 1, 16, 12, 0, 0, 0, time.UTC)))
	require.NoError(t, file.Validate())
}
