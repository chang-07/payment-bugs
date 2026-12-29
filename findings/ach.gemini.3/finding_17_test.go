package ach

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding17_ReaderHonorsCustomReturnCodesForIATReturns(t *testing.T) {
	opts := &ValidateOpts{
		CustomReturnCodes: true,
	}

	ibh := NewIATBatchHeader()
	ibh.ServiceClassCode = CreditsOnly
	ibh.ForeignExchangeIndicator = "FF"
	ibh.ForeignExchangeReferenceIndicator = 3
	ibh.ISODestinationCountryCode = "US"
	ibh.OriginatorIdentification = "123456789"
	ibh.StandardEntryClassCode = IAT
	ibh.CompanyEntryDescription = "RETURN"
	ibh.ISOOriginatingCurrencyCode = "USD"
	ibh.ISODestinationCurrencyCode = "USD"
	ibh.EffectiveEntryDate = "250115"
	ibh.ODFIIdentification = "23138010"

	ed := NewIATEntryDetail()
	ed.TransactionCode = CheckingReturnNOCCredit
	ed.SetRDFI("121042882")
	ed.AddendaRecords = 8
	ed.DFIAccountNumber = "123456789"
	ed.Amount = 10000
	ed.AddendaRecordIndicator = 1
	ed.Category = CategoryReturn
	ed.SetTraceNumber(ibh.ODFIIdentification, 1)

	a10 := NewAddenda10()
	a10.TransactionTypeCode = "ANN"
	a10.ForeignPaymentAmount = 10000
	a10.Name = "Receiver"
	a10.EntryDetailSequenceNumber = 1
	ed.Addenda10 = a10

	a11 := NewAddenda11()
	a11.OriginatorName = "Originator"
	a11.OriginatorStreetAddress = "123 Main St"
	a11.EntryDetailSequenceNumber = 1
	ed.Addenda11 = a11

	a12 := NewAddenda12()
	a12.OriginatorCityStateProvince = `New York*NY\`
	a12.OriginatorCountryPostalCode = `US*10001\`
	a12.EntryDetailSequenceNumber = 1
	ed.Addenda12 = a12

	a13 := NewAddenda13()
	a13.ODFIName = "Origin Bank"
	a13.ODFIIDNumberQualifier = "01"
	a13.ODFIIdentification = "231380104"
	a13.ODFIBranchCountryCode = "US"
	a13.EntryDetailSequenceNumber = 1
	ed.Addenda13 = a13

	a14 := NewAddenda14()
	a14.RDFIName = "Dest Bank"
	a14.RDFIIDNumberQualifier = "01"
	a14.RDFIIdentification = "121042882"
	a14.RDFIBranchCountryCode = "US"
	a14.EntryDetailSequenceNumber = 1
	ed.Addenda14 = a14

	a15 := NewAddenda15()
	a15.ReceiverStreetAddress = "456 Oak Ave"
	a15.EntryDetailSequenceNumber = 1
	ed.Addenda15 = a15

	a16 := NewAddenda16()
	a16.ReceiverCityStateProvince = `Austin*TX\`
	a16.ReceiverCountryPostalCode = `US*78701\`
	a16.EntryDetailSequenceNumber = 1
	ed.Addenda16 = a16

	a99 := NewAddenda99()
	a99.SetValidation(opts)
	a99.ReturnCode = "R97" // non-standard custom return code
	a99.OriginalTrace = "231380100000001"
	a99.OriginalDFI = "12104288"
	a99.TraceNumber = "231380100000001"
	ed.Addenda99 = a99

	b := NewIATBatch(ibh)
	b.SetValidation(opts)
	b.AddEntry(ed)
	require.NoError(t, b.Create())

	file := NewFile()
	fh := NewFileHeader()
	fh.ImmediateDestination = "121042882"
	fh.ImmediateOrigin = "231380104"
	fh.FileCreationDate = "250114"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Dest Bank"
	fh.ImmediateOriginName = "Origin Bank"
	file.SetHeader(fh)
	file.SetValidation(opts)
	file.AddIATBatch(b)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))

	r := NewReader(bytes.NewReader(buf.Bytes()))
	r.SetValidation(opts)
	readFile, err := r.Read()
	require.NoError(t, err)
	require.Len(t, readFile.IATBatches, 1)
	require.Equal(t, "R97", readFile.IATBatches[0].Entries[0].Addenda99.ReturnCode)
}
