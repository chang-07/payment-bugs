package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding10_SegmentFilePreservesIATHeaderFields(t *testing.T) {
	makeIATEntry := func(txCode, amount, seq int) *IATEntryDetail {
		ed := NewIATEntryDetail()
		ed.TransactionCode = txCode
		ed.SetRDFI("121042882")
		ed.AddendaRecords = 7
		ed.DFIAccountNumber = "123456789"
		ed.Amount = amount
		ed.AddendaRecordIndicator = 1
		ed.SetTraceNumber("23138010", seq)

		a10 := NewAddenda10()
		a10.TransactionTypeCode = "ANN"
		a10.ForeignPaymentAmount = amount
		a10.Name = "Receiver Name"
		a10.EntryDetailSequenceNumber = seq
		ed.Addenda10 = a10

		a11 := NewAddenda11()
		a11.OriginatorName = "Originator Name"
		a11.OriginatorStreetAddress = "123 Main St"
		a11.EntryDetailSequenceNumber = seq
		ed.Addenda11 = a11

		a12 := NewAddenda12()
		a12.OriginatorCityStateProvince = `New York*NY\`
		a12.OriginatorCountryPostalCode = `US*10001\`
		a12.EntryDetailSequenceNumber = seq
		ed.Addenda12 = a12

		a13 := NewAddenda13()
		a13.ODFIName = "Origin Bank"
		a13.ODFIIDNumberQualifier = "01"
		a13.ODFIIdentification = "231380104"
		a13.ODFIBranchCountryCode = "US"
		a13.EntryDetailSequenceNumber = seq
		ed.Addenda13 = a13

		a14 := NewAddenda14()
		a14.RDFIName = "Dest Bank"
		a14.RDFIIDNumberQualifier = "01"
		a14.RDFIIdentification = "121042882"
		a14.RDFIBranchCountryCode = "US"
		a14.EntryDetailSequenceNumber = seq
		ed.Addenda14 = a14

		a15 := NewAddenda15()
		a15.ReceiverStreetAddress = "456 Oak Ave"
		a15.EntryDetailSequenceNumber = seq
		ed.Addenda15 = a15

		a16 := NewAddenda16()
		a16.ReceiverCityStateProvince = `Austin*TX\`
		a16.ReceiverCountryPostalCode = `US*78701\`
		a16.EntryDetailSequenceNumber = seq
		ed.Addenda16 = a16

		return ed
	}

	ibh := NewIATBatchHeader()
	ibh.ServiceClassCode = MixedDebitsAndCredits
	ibh.ForeignExchangeIndicator = "FV"
	ibh.ForeignExchangeReferenceIndicator = 1
	ibh.ForeignExchangeReference = "1.23456"
	ibh.ISODestinationCountryCode = "US"
	ibh.OriginatorIdentification = "123456789"
	ibh.StandardEntryClassCode = IAT
	ibh.CompanyEntryDescription = "PAYMENT"
	ibh.ISOOriginatingCurrencyCode = "USD"
	ibh.ISODestinationCurrencyCode = "USD"
	ibh.EffectiveEntryDate = "250115"
	ibh.OriginatorStatusCode = 1
	ibh.ODFIIdentification = "23138010"

	iatBatch := NewIATBatch(ibh)
	iatBatch.AddEntry(makeIATEntry(CheckingCredit, 10000, 1))
	iatBatch.AddEntry(makeIATEntry(CheckingDebit, 20000, 2))
	require.NoError(t, iatBatch.Create())

	file := NewFile()
	fh := NewFileHeader()
	fh.ImmediateDestination = "121042882"
	fh.ImmediateOrigin = "231380104"
	fh.FileCreationDate = "250114"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Dest Bank"
	fh.ImmediateOriginName = "Origin Bank"
	file.SetHeader(fh)
	file.AddIATBatch(iatBatch)
	require.NoError(t, file.Create())

	creditFile, debitFile, err := file.SegmentFile(nil)
	require.NoError(t, err)
	require.Len(t, creditFile.IATBatches, 1)
	require.Len(t, debitFile.IATBatches, 1)

	require.Equal(t, "250115", creditFile.IATBatches[0].Header.EffectiveEntryDate)
	require.Equal(t, "1.23456", creditFile.IATBatches[0].Header.ForeignExchangeReference)
	require.Equal(t, "250115", debitFile.IATBatches[0].Header.EffectiveEntryDate)
	require.Equal(t, "1.23456", debitFile.IATBatches[0].Header.ForeignExchangeReference)
}
