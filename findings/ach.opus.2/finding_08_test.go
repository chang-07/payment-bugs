package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The ADV File Control Entry Hash is a 10 digit field holding the least
// significant 10 digits of the sum of batch entry hashes. File.Create must
// produce a value that File.Validate accepts.
func TestFinding08_ADVFileEntryHashKeepsTenDigits(t *testing.T) {
	file := NewFile()
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260114"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	file.SetHeader(fh)

	for b := 0; b < 2; b++ {
		bh := NewBatchHeader()
		bh.ServiceClassCode = AutomatedAccountingAdvices
		bh.CompanyName = "Your Company, inc"
		bh.CompanyIdentification = "121042882"
		bh.StandardEntryClassCode = ADV
		bh.CompanyEntryDescription = "Accounting"
		bh.EffectiveEntryDate = "260115"
		bh.ODFIIdentification = "12104288"
		bh.OriginatorStatusCode = 0

		batch := NewBatchADV(bh)
		for i := 0; i < 100; i++ {
			ed := NewADVEntryDetail()
			ed.TransactionCode = CreditForDebitsOriginated
			ed.SetRDFI("999999992")
			ed.DFIAccountNumber = "744-5678-99"
			ed.Amount = 50000
			ed.AdviceRoutingNumber = "121042882"
			ed.FileIdentification = "11131"
			ed.IndividualName = "Name"
			ed.ACHOperatorRoutingNumber = "01100001"
			ed.JulianDay = 50
			ed.SequenceNumber = 1
			batch.AddADVEntry(ed)
		}
		require.NoError(t, batch.Create())
		require.Equal(t, 9999999900, batch.GetADVControl().EntryHash)
		file.AddBatch(batch)
	}

	require.NoError(t, file.Create())
	// 9999999900 + 9999999900 = 19999999800 -> least significant 10 digits
	require.Equal(t, 9999999800, file.ADVControl.EntryHash)
	require.NoError(t, file.Validate())
}
