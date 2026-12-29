package ach

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Reversing a loan debit (55) produces a loan credit (52). The reversed batch
// only holds credits, so its ServiceClassCode must be 220 (credits only) and
// the reversed file must still be valid.
func TestFinding04_ReversalOfLoanDebitIsCreditsOnly(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.StandardEntryClassCode = PPD
	bh.CompanyName = "ACME Corporation"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = "LOAN"
	bh.EffectiveEntryDate = "260115"
	bh.ODFIIdentification = "12104288"

	ed := NewEntryDetail()
	ed.TransactionCode = LoanDebit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "123456789"
	ed.Amount = 12500
	ed.IndividualName = "Wade Arnold"
	ed.SetTraceNumber(bh.ODFIIdentification, 1)

	batch := NewBatchPPD(bh)
	batch.AddEntry(ed)
	require.NoError(t, batch.Create())

	file := NewFile()
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260114"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	file.SetHeader(fh)
	file.AddBatch(batch)
	require.NoError(t, file.Create())

	require.NoError(t, file.Reversal(time.Date(2026, time.January, 20, 10, 0, 0, 0, time.UTC)))

	b := file.Batches[0]
	require.Equal(t, LoanCredit, b.GetEntries()[0].TransactionCode)
	require.Equal(t, CreditsOnly, b.GetHeader().ServiceClassCode)
	require.Equal(t, CreditsOnly, b.GetControl().ServiceClassCode)
	require.Equal(t, 12500, b.GetControl().TotalCreditEntryDollarAmount)
	require.Equal(t, 0, b.GetControl().TotalDebitEntryDollarAmount)
	require.NoError(t, file.Validate())
}
