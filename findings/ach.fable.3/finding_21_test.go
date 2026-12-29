package ach

import (
	"testing"
)

func finding21FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "190816"
	fh.FileCreationTime = "1055"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	return fh
}

func finding21IATBatchHeader(serviceClassCode int, effectiveEntryDate string) *IATBatchHeader {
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

func finding21IATEntry(seq int, transactionCode int, amount int) *IATEntryDetail {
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

var _ = finding21FileHeader

// The Service Class Code of a batch says which kinds of entries it holds:
// 220 = credits only, 225 = debits only. Normal batches reject an entry of
// the other kind; IAT batches have to do the same.
func TestFinding21_IATCreditsOnlyBatchRejectsDebitEntry(t *testing.T) {
	// Control: a credit entry in a credits-only batch is valid.
	valid := NewIATBatch(finding21IATBatchHeader(CreditsOnly, "190817"))
	valid.AddEntry(finding21IATEntry(1, CheckingCredit, 100000))
	if err := valid.Create(); err != nil {
		t.Fatalf("test setup: batch.Create: %v", err)
	}

	batch := NewIATBatch(finding21IATBatchHeader(CreditsOnly, "190817"))
	batch.AddEntry(finding21IATEntry(1, CheckingDebit, 100000))
	if err := batch.Create(); err == nil {
		t.Errorf("credits-only IAT batch (220) accepted a debit entry; batch control debit total is %d",
			batch.GetControl().TotalDebitEntryDollarAmount)
	}
}

func TestFinding21_IATDebitsOnlyBatchRejectsCreditEntry(t *testing.T) {
	// Control: a debit entry in a debits-only batch is valid.
	valid := NewIATBatch(finding21IATBatchHeader(DebitsOnly, "190817"))
	valid.AddEntry(finding21IATEntry(1, CheckingDebit, 100000))
	if err := valid.Create(); err != nil {
		t.Fatalf("test setup: batch.Create: %v", err)
	}

	batch := NewIATBatch(finding21IATBatchHeader(DebitsOnly, "190817"))
	batch.AddEntry(finding21IATEntry(1, SavingsCredit, 100000))
	if err := batch.Create(); err == nil {
		t.Errorf("debits-only IAT batch (225) accepted a credit entry; batch control credit total is %d",
			batch.GetControl().TotalCreditEntryDollarAmount)
	}
}
