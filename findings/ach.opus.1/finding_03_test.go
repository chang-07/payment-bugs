package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func finding03ADVHeader() *BatchHeader {
	bh := NewBatchHeader()
	bh.ServiceClassCode = AutomatedAccountingAdvices
	bh.StandardEntryClassCode = ADV
	bh.CompanyName = "Your Company, inc"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = "Accounting"
	bh.ODFIIdentification = "12104288"
	bh.OriginatorStatusCode = 0
	bh.EffectiveEntryDate = "260105"
	return bh
}

func finding03ADVEntry(seq int) *ADVEntryDetail {
	entry := NewADVEntryDetail()
	entry.TransactionCode = CreditForDebitsOriginated
	entry.SetRDFI("999999992")
	entry.DFIAccountNumber = "744-5678-99"
	entry.Amount = 50000
	entry.AdviceRoutingNumber = "121042882"
	entry.FileIdentification = "11131"
	entry.IndividualName = "Name"
	entry.ACHOperatorRoutingNumber = "01100001"
	entry.JulianDay = 50
	entry.SequenceNumber = seq
	return entry
}

// The file Entry Hash is the sum of batch entry hashes truncated to its
// 10 least significant digits. ADV files must follow the same rule so that
// File.Create produces a file which passes File.Validate.
func TestFinding03_ADVFileEntryHashTruncated(t *testing.T) {
	file := NewFile()
	file.Header = staticFileHeaderFinding03()

	for b := 0; b < 2; b++ {
		batch := NewBatchADV(finding03ADVHeader())
		for i := 0; i < 70; i++ {
			batch.AddADVEntry(finding03ADVEntry(i + 1))
		}
		require.NoError(t, batch.Create())
		file.AddBatch(batch)
	}
	require.NoError(t, file.Create())

	// 140 entries * 99999999 = 13999999860 which overflows the 10 digit field
	require.Equal(t, 3999999860, file.ADVControl.EntryHash)
	require.NoError(t, file.Validate())
}

func staticFileHeaderFinding03() FileHeader {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260101"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	return fh
}
