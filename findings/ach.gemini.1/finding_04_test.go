package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 04: File.createFileADV does not truncate ADVControl.EntryHash to 10
// least-significant digits, so ADV files whose batch hashes sum over 10 digits
// store an untruncated EntryHash and immediately fail File.Validate().
func TestFinding04_ADVFileCreateEntryHashTruncation(t *testing.T) {
	makeADVBatch := func(batchNum int) *BatchADV {
		bh := NewBatchHeader()
		bh.ServiceClassCode = AutomatedAccountingAdvices
		bh.CompanyName = "ACH Operator"
		bh.CompanyIdentification = "121042882"
		bh.StandardEntryClassCode = ADV
		bh.CompanyEntryDescription = "ADVICE"
		bh.OriginatorStatusCode = 0
		bh.ODFIIdentification = "12104288"
		bh.BatchNumber = batchNum

		batch := NewBatchADV(bh)
		// 100 entries with 8-digit RDFI 60000000 => batch EntryHash = 6,000,000,000
		for i := 1; i <= 100; i++ {
			ed := NewADVEntryDetail()
			ed.TransactionCode = CreditForDebitsOriginated
			ed.SetRDFI("600000002")
			ed.DFIAccountNumber = "123456789"
			ed.Amount = 1000
			ed.AdviceRoutingNumber = "121042882"
			ed.IndividualName = "Receiver Bank"
			ed.ACHOperatorRoutingNumber = "01100001"
			ed.JulianDay = 10
			ed.SequenceNumber = i
			batch.AddADVEntry(ed)
		}
		require.NoError(t, batch.Create())
		return batch
	}

	file := NewFile()
	file.SetHeader(mockFileHeader())
	file.AddBatch(makeADVBatch(1))
	file.AddBatch(makeADVBatch(2))

	// Sum of batch hashes is 12,000,000,000; 10 least-significant digits = 2,000,000,000.
	require.NoError(t, file.Create())
	require.Equal(t, 2000000000, file.ADVControl.EntryHash)
	require.NoError(t, file.Validate())
}
