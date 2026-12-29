package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding06_FileCreateADVTruncatesEntryHash(t *testing.T) {
	makeADVBatch := func(batchNum int) *BatchADV {
		bh := NewBatchHeader()
		bh.ServiceClassCode = AutomatedAccountingAdvices
		bh.CompanyName = "ACH Operator"
		bh.CompanyIdentification = "121042882"
		bh.StandardEntryClassCode = ADV
		bh.CompanyEntryDescription = "ADVICE"
		bh.EffectiveEntryDate = "250115"
		bh.OriginatorStatusCode = 0
		bh.ODFIIdentification = "12104288"
		bh.BatchNumber = batchNum

		b := NewBatchADV(bh)
		// 100 entries with 8-digit RDFI 99999999 gives a 10-digit batch EntryHash of 9_999_999_900.
		for i := 1; i <= 100; i++ {
			ed := NewADVEntryDetail()
			ed.TransactionCode = CreditForDebitsOriginated
			ed.SetRDFI("999999992") // 3*9+7*9+1*9+3*9+7*9+1*9+3*9+7*9 = 288 -> check digit 2
			ed.DFIAccountNumber = "123456789"
			ed.Amount = 100
			ed.AdviceRoutingNumber = "121042882"
			ed.IndividualName = "Recipient"
			ed.ACHOperatorRoutingNumber = "12104288"
			ed.JulianDay = 15
			ed.SequenceNumber = i
			b.AddADVEntry(ed)
		}
		require.NoError(t, b.Create())
		return b
	}

	file := NewFile()
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "250114"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Dest Bank"
	fh.ImmediateOriginName = "Origin Bank"
	file.SetHeader(fh)

	// Two batches with EntryHash 9_999_999_900 each sum to 19_999_999_800 (> 10 digits).
	file.AddBatch(makeADVBatch(1))
	file.AddBatch(makeADVBatch(2))

	require.NoError(t, file.Create())
	require.Equal(t, 9_999_999_800, file.ADVControl.EntryHash)
	require.NoError(t, file.Validate())
}
