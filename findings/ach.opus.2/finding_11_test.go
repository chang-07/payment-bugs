package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A forward MTE entry without its required Addenda02 must be rejected with an
// error (like POS and SHR do), not crash the program.
func TestFinding11_MTEWithoutAddenda02ReturnsError(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.StandardEntryClassCode = MTE
	bh.CompanyName = "Payee Name"
	bh.CompanyIdentification = "231380104"
	bh.CompanyEntryDescription = "ACH MTE"
	bh.EffectiveEntryDate = "260115"
	bh.ODFIIdentification = "23138010"

	ed := NewEntryDetail()
	ed.TransactionCode = CheckingDebit
	ed.SetRDFI("031300012")
	ed.DFIAccountNumber = "744-5678-99"
	ed.Amount = 10000
	ed.SetOriginalTraceNumber("031300010000001")
	ed.SetReceivingCompany("JANE DOE")
	ed.SetTraceNumber(bh.ODFIIdentification, 1)
	ed.Category = CategoryForward

	batch := NewBatchMTE(bh)
	batch.AddEntry(ed)

	var err error
	require.NotPanics(t, func() {
		err = batch.Create()
	})
	require.Error(t, err)

	var invalid []InvalidEntry
	require.NotPanics(t, func() {
		invalid = batch.InvalidEntries()
	})
	require.NotEmpty(t, invalid)
}
