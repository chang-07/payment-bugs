package ach

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Finding 02: File.Reversal marks hasDebits=true instead of hasCredits=true when
// reversing a LoanDebit (55) to LoanCredit (52), setting ServiceClassCode to
// DebitsOnly (225) on a credit-only reversal batch so validation fails.
func TestFinding02_FileReversalLoanDebitServiceClassCode(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.CompanyName = "Loan Servicer"
	bh.CompanyIdentification = "121042882"
	bh.StandardEntryClassCode = PPD
	bh.CompanyEntryDescription = "REVERSAL"
	bh.EffectiveEntryDate = "260105"
	bh.ODFIIdentification = "12104288"

	ed := NewEntryDetail()
	ed.TransactionCode = LoanDebit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "55555555"
	ed.Amount = 50000
	ed.IndividualName = "Jane Doe"
	ed.SetTraceNumber(bh.ODFIIdentification, 1)

	batch := NewBatchPPD(bh)
	batch.AddEntry(ed)
	require.NoError(t, batch.Create())

	file := NewFile()
	file.SetHeader(mockFileHeader())
	file.AddBatch(batch)
	require.NoError(t, file.Create())
	require.NoError(t, file.Validate())

	err := file.Reversal(time.Date(2026, 1, 6, 12, 0, 0, 0, time.UTC))
	require.NoError(t, err)

	reversed := file.Batches[0]
	require.Equal(t, LoanCredit, reversed.GetEntries()[0].TransactionCode)
	require.Equal(t, CreditsOnly, reversed.GetHeader().ServiceClassCode)
	require.Equal(t, CreditsOnly, reversed.GetControl().ServiceClassCode)
	require.NoError(t, file.Validate())
}
