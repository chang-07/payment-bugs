package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func finding06IATEntry(odfi string, seq, txCode, amount int) *IATEntryDetail {
	ed := NewIATEntryDetail()
	ed.TransactionCode = txCode
	ed.SetRDFI("121042882")
	ed.AddendaRecords = 7
	ed.DFIAccountNumber = "123456789"
	ed.Amount = amount
	ed.SetTraceNumber(odfi, seq)
	ed.Category = CategoryForward

	a10 := NewAddenda10()
	a10.TransactionTypeCode = "ANN"
	a10.ForeignPaymentAmount = amount
	a10.Name = "BEK Solutions"
	ed.Addenda10 = a10

	a11 := NewAddenda11()
	a11.OriginatorName = "BEK Solutions"
	a11.OriginatorStreetAddress = "15 West Place Street"
	ed.Addenda11 = a11

	a12 := NewAddenda12()
	a12.OriginatorCityStateProvince = "JacobsTown*PA\\"
	a12.OriginatorCountryPostalCode = "US*19305\\"
	ed.Addenda12 = a12

	a13 := NewAddenda13()
	a13.ODFIName = "Wells Fargo"
	a13.ODFIIDNumberQualifier = "01"
	a13.ODFIIdentification = "121042882"
	a13.ODFIBranchCountryCode = "US"
	ed.Addenda13 = a13

	a14 := NewAddenda14()
	a14.RDFIName = "Citadel Bank"
	a14.RDFIIDNumberQualifier = "01"
	a14.RDFIIdentification = "231380104"
	a14.RDFIBranchCountryCode = "CA"
	ed.Addenda14 = a14

	a15 := NewAddenda15()
	a15.ReceiverIDNumber = "987465493213987"
	a15.ReceiverStreetAddress = "2121 Front Street"
	ed.Addenda15 = a15

	a16 := NewAddenda16()
	a16.ReceiverCityStateProvince = "LetterTown*AB\\"
	a16.ReceiverCountryPostalCode = "CA*80014\\"
	ed.Addenda16 = a16
	return ed
}

// When a mixed IAT batch is segmented into credit and debit files the new IAT
// batch headers must keep the original Effective Entry Date (settlement date
// requested by the originator).
func TestFinding06_SegmentFileKeepsIATEffectiveEntryDate(t *testing.T) {
	bh := NewIATBatchHeader()
	bh.ServiceClassCode = MixedDebitsAndCredits
	bh.ForeignExchangeIndicator = "FF"
	bh.ForeignExchangeReferenceIndicator = 3
	bh.ISODestinationCountryCode = "US"
	bh.OriginatorIdentification = "123456789"
	bh.StandardEntryClassCode = IAT
	bh.CompanyEntryDescription = "TRADEPAYMT"
	bh.ISOOriginatingCurrencyCode = "CAD"
	bh.ISODestinationCurrencyCode = "USD"
	bh.ODFIIdentification = "23138010"
	bh.EffectiveEntryDate = "260115"

	batch := NewIATBatch(bh)
	batch.AddEntry(finding06IATEntry(bh.ODFIIdentification, 1, CheckingCredit, 100000))
	batch.AddEntry(finding06IATEntry(bh.ODFIIdentification, 2, CheckingDebit, 50000))
	require.NoError(t, batch.Create())

	file := NewFile()
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260114"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	file.SetHeader(fh)
	file.AddIATBatch(batch)
	require.NoError(t, file.Create())

	creditFile, debitFile, err := file.SegmentFile(NewSegmentFileConfiguration())
	require.NoError(t, err)

	require.Len(t, creditFile.IATBatches, 1)
	require.Len(t, debitFile.IATBatches, 1)
	require.Equal(t, "260115", creditFile.IATBatches[0].GetHeader().EffectiveEntryDate)
	require.Equal(t, "260115", debitFile.IATBatches[0].GetHeader().EffectiveEntryDate)
}
