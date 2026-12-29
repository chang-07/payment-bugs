package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding11_IATBatchHeaderEqualChecksEffectiveEntryDate(t *testing.T) {
	makeIATFile := func(effectiveEntryDate string, seq int) *File {
		ibh := NewIATBatchHeader()
		ibh.ServiceClassCode = CreditsOnly
		ibh.ForeignExchangeIndicator = "FF"
		ibh.ForeignExchangeReferenceIndicator = 3
		ibh.ISODestinationCountryCode = "US"
		ibh.OriginatorIdentification = "123456789"
		ibh.StandardEntryClassCode = IAT
		ibh.CompanyEntryDescription = "PAYMENT"
		ibh.ISOOriginatingCurrencyCode = "USD"
		ibh.ISODestinationCurrencyCode = "USD"
		ibh.EffectiveEntryDate = effectiveEntryDate
		ibh.ODFIIdentification = "23138010"

		ed := NewIATEntryDetail()
		ed.TransactionCode = CheckingCredit
		ed.SetRDFI("121042882")
		ed.AddendaRecords = 7
		ed.DFIAccountNumber = "123456789"
		ed.Amount = 10000
		ed.AddendaRecordIndicator = 1
		ed.SetTraceNumber(ibh.ODFIIdentification, seq)

		a10 := NewAddenda10()
		a10.TransactionTypeCode = "ANN"
		a10.ForeignPaymentAmount = 10000
		a10.Name = "Receiver"
		a10.EntryDetailSequenceNumber = seq
		ed.Addenda10 = a10

		a11 := NewAddenda11()
		a11.OriginatorName = "Originator"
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

		b := NewIATBatch(ibh)
		b.AddEntry(ed)
		require.NoError(t, b.Create())

		f := NewFile()
		fh := NewFileHeader()
		fh.ImmediateDestination = "121042882"
		fh.ImmediateOrigin = "231380104"
		fh.FileCreationDate = "250114"
		fh.FileCreationTime = "1200"
		fh.ImmediateDestinationName = "Dest Bank"
		fh.ImmediateOriginName = "Origin Bank"
		f.SetHeader(fh)
		f.AddIATBatch(b)
		require.NoError(t, f.Create())
		return f
	}

	f1 := makeIATFile("250115", 1)
	f2 := makeIATFile("250120", 2)

	// Batches with different EffectiveEntryDate must not be considered equal or merged together.
	require.False(t, f1.IATBatches[0].Header.Equal(f2.IATBatches[0].Header))

	merged, err := MergeFiles([]*File{f1, f2})
	require.NoError(t, err)
	require.Len(t, merged, 1)
	require.Len(t, merged[0].IATBatches, 2)
}
