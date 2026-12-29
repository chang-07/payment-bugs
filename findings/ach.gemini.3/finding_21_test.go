package ach

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding21_IATBatchValidateChecksServiceClassVsTransactionCode(t *testing.T) {
	ibh := NewIATBatchHeader()
	ibh.ServiceClassCode = CreditsOnly // 220: credits only
	ibh.ForeignExchangeIndicator = "FF"
	ibh.ForeignExchangeReferenceIndicator = 3
	ibh.ISODestinationCountryCode = "US"
	ibh.OriginatorIdentification = "123456789"
	ibh.StandardEntryClassCode = IAT
	ibh.CompanyEntryDescription = "PAYMENT"
	ibh.ISOOriginatingCurrencyCode = "USD"
	ibh.ISODestinationCurrencyCode = "USD"
	ibh.EffectiveEntryDate = "250115"
	ibh.ODFIIdentification = "23138010"

	ed := NewIATEntryDetail()
	ed.TransactionCode = CheckingDebit // 27: debit entry in a CreditsOnly batch!
	ed.SetRDFI("121042882")
	ed.AddendaRecords = 7
	ed.DFIAccountNumber = "123456789"
	ed.Amount = 10000
	ed.AddendaRecordIndicator = 1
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

	batch := NewIATBatch(ibh)
	batch.AddEntry(ed)

	// A CreditsOnly (220) IATBatch containing a debit entry (27) violates NACHA rules
	// and must fail validation.
	require.Error(t, batch.Create())
}
