package ach

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFinding01_ReversalLoanDebitSetsCreditsOnly(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.CompanyName = "Acme Loan Co"
	bh.CompanyIdentification = "123456789"
	bh.StandardEntryClassCode = PPD
	bh.CompanyEntryDescription = "LOANREV"
	bh.EffectiveEntryDate = "250115"
	bh.ODFIIdentification = "12104288"

	ed := NewEntryDetail()
	ed.TransactionCode = LoanDebit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "987654321"
	ed.Amount = 50000
	ed.IndividualName = "Jane Doe"
	ed.SetTraceNumber(bh.ODFIIdentification, 1)

	batch := NewBatchPPD(bh)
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

	// Reversing a LoanDebit (55) converts it to LoanCredit (52), so the batch
	// contains only credits and must have ServiceClassCode CreditsOnly (220).
	require.NoError(t, file.Reversal(time.Date(2025, 1, 16, 12, 0, 0, 0, time.UTC)))

	revBatch := file.Batches[0]
	require.Equal(t, LoanCredit, revBatch.GetEntries()[0].TransactionCode)
	require.Equal(t, CreditsOnly, revBatch.GetHeader().ServiceClassCode)
	require.Equal(t, CreditsOnly, revBatch.GetControl().ServiceClassCode)
	require.NoError(t, file.Validate())
}
