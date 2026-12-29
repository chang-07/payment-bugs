package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding19_BatchMTEValidateMissingAddenda02NoPanic(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.CompanyName = "ATM Network"
	bh.CompanyIdentification = "123456789"
	bh.StandardEntryClassCode = MTE
	bh.CompanyEntryDescription = "CASHWDL"
	bh.EffectiveEntryDate = "250115"
	bh.ODFIIdentification = "12104288"

	ed := NewEntryDetail()
	ed.TransactionCode = CheckingDebit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "123456789"
	ed.Amount = 2000
	ed.IdentificationNumber = "CARD1234"
	ed.IndividualName = "Jane Doe"
	ed.AddendaRecordIndicator = 0
	ed.SetTraceNumber(bh.ODFIIdentification, 1)
	// Intentionally omit mandatory Addenda02.

	batch := NewBatchMTE(bh)
	batch.AddEntry(ed)

	var err error
	require.NotPanics(t, func() {
		err = batch.Create()
	})
	require.Error(t, err)
}
