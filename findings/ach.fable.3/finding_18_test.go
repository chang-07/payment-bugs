package ach

import (
	"testing"
)

func finding18FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "190816"
	fh.FileCreationTime = "1055"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	return fh
}

func finding18IATBatchHeader(serviceClassCode int, effectiveEntryDate string) *IATBatchHeader {
	bh := NewIATBatchHeader()
	bh.ServiceClassCode = serviceClassCode
	bh.ForeignExchangeIndicator = "FV"
	bh.ForeignExchangeReferenceIndicator = 2
	bh.ForeignExchangeReference = "REF12345"
	bh.ISODestinationCountryCode = "US"
	bh.OriginatorIdentification = "123456789"
	bh.StandardEntryClassCode = IAT
	bh.CompanyEntryDescription = "TRADEPAYMT"
	bh.ISOOriginatingCurrencyCode = "CAD"
	bh.ISODestinationCurrencyCode = "USD"
	bh.ODFIIdentification = "23138010"
	bh.EffectiveEntryDate = effectiveEntryDate
	bh.OriginatorStatusCode = 1
	return bh
}

func finding18IATEntry(seq int, transactionCode int, amount int) *IATEntryDetail {
	entry := NewIATEntryDetail()
	entry.TransactionCode = transactionCode
	entry.SetRDFI("121042882")
	entry.AddendaRecords = 7
	entry.DFIAccountNumber = "123456789"
	entry.Amount = amount
	entry.SetTraceNumber("23138010", seq)

	addenda10 := NewAddenda10()
	addenda10.TransactionTypeCode = "ANN"
	addenda10.ForeignPaymentAmount = amount
	addenda10.ForeignTraceNumber = "928383-23938"
	addenda10.Name = "BEK Enterprises"
	entry.Addenda10 = addenda10

	addenda11 := NewAddenda11()
	addenda11.OriginatorName = "BEK Solutions"
	addenda11.OriginatorStreetAddress = "15 West Place Street"
	entry.Addenda11 = addenda11

	addenda12 := NewAddenda12()
	addenda12.OriginatorCityStateProvince = "JacobsTown*PA\\"
	addenda12.OriginatorCountryPostalCode = "US*19305\\"
	entry.Addenda12 = addenda12

	addenda13 := NewAddenda13()
	addenda13.ODFIName = "Wells Fargo"
	addenda13.ODFIIDNumberQualifier = "01"
	addenda13.ODFIIdentification = "121042882"
	addenda13.ODFIBranchCountryCode = "US"
	entry.Addenda13 = addenda13

	addenda14 := NewAddenda14()
	addenda14.RDFIName = "Citadel Bank"
	addenda14.RDFIIDNumberQualifier = "01"
	addenda14.RDFIIdentification = "231380104"
	addenda14.RDFIBranchCountryCode = "US"
	entry.Addenda14 = addenda14

	addenda15 := NewAddenda15()
	addenda15.ReceiverIDNumber = "987465493213987"
	addenda15.ReceiverStreetAddress = "2121 Front Street"
	entry.Addenda15 = addenda15

	addenda16 := NewAddenda16()
	addenda16.ReceiverCityStateProvince = "LetterTown*AB\\"
	addenda16.ReceiverCountryPostalCode = "CA*80014\\"
	entry.Addenda16 = addenda16

	return entry
}

var _ = finding18FileHeader

// An ACH amount is an unsigned 10 digit field. A negative amount is rejected
// for normal entries and has to be rejected for IAT entries as well, otherwise
// a record such as "000000-500" is written and the batch totals shrink.
func TestFinding18_IATEntryWithNegativeAmountIsRejected(t *testing.T) {
	// Control: the same batch with a positive amount is valid.
	valid := NewIATBatch(finding18IATBatchHeader(CreditsOnly, "190817"))
	valid.AddEntry(finding18IATEntry(1, CheckingCredit, 500))
	if err := valid.Create(); err != nil {
		t.Fatalf("test setup: batch.Create: %v", err)
	}

	entry := finding18IATEntry(1, CheckingCredit, 500)
	entry.Amount = -500

	batch := NewIATBatch(finding18IATBatchHeader(CreditsOnly, "190817"))
	batch.AddEntry(entry)
	if err := batch.Create(); err == nil {
		t.Errorf("IATBatch.Create accepted an entry with Amount=-500 (record %q, batch credit total %d)",
			entry.String(), batch.GetControl().TotalCreditEntryDollarAmount)
	}
}

func TestFinding18_IATEntryDetailValidateNegativeAmount(t *testing.T) {
	valid := finding18IATEntry(1, CheckingCredit, 500)
	if err := valid.Validate(); err != nil {
		t.Fatalf("test setup: IATEntryDetail.Validate: %v", err)
	}

	entry := finding18IATEntry(1, CheckingCredit, 500)
	entry.Amount = -500
	if err := entry.Validate(); err == nil {
		t.Error("IATEntryDetail.Validate accepted Amount=-500")
	}
}
