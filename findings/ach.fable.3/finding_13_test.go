package ach

import (
	"testing"
)

func finding13FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "190816"
	fh.FileCreationTime = "1055"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	return fh
}

func finding13IATBatchHeader(serviceClassCode int, effectiveEntryDate string) *IATBatchHeader {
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

func finding13IATEntry(seq int, transactionCode int, amount int) *IATEntryDetail {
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

// SegmentFile splits a mixed IAT batch into a credit batch and a debit batch.
// The new batches describe the same payments, so they must keep the header
// data of the original batch, in particular the Effective Entry Date (the
// requested settlement date) and the Foreign Exchange Reference.
func TestFinding13_SegmentFileKeepsIATBatchHeaderData(t *testing.T) {
	batch := NewIATBatch(finding13IATBatchHeader(MixedDebitsAndCredits, "190817"))
	batch.AddEntry(finding13IATEntry(1, CheckingCredit, 100000))
	batch.AddEntry(finding13IATEntry(2, CheckingDebit, 200000))
	if err := batch.Create(); err != nil {
		t.Fatalf("test setup: batch.Create: %v", err)
	}

	file := NewFile().SetHeader(finding13FileHeader())
	file.AddIATBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("test setup: file.Create: %v", err)
	}

	creditFile, debitFile, err := file.SegmentFile(nil)
	if err != nil {
		t.Fatalf("SegmentFile: %v", err)
	}
	if len(creditFile.IATBatches) != 1 || len(debitFile.IATBatches) != 1 {
		t.Fatalf("got %d credit and %d debit IAT batches, want 1 and 1", len(creditFile.IATBatches), len(debitFile.IATBatches))
	}

	check := func(name string, bh *IATBatchHeader) {
		t.Helper()
		if bh.EffectiveEntryDate != "190817" {
			t.Errorf("%s batch: EffectiveEntryDate=%q, want %q", name, bh.EffectiveEntryDate, "190817")
		}
		if bh.ForeignExchangeReference != "REF12345" {
			t.Errorf("%s batch: ForeignExchangeReference=%q, want %q", name, bh.ForeignExchangeReference, "REF12345")
		}
	}
	check("credit", creditFile.IATBatches[0].GetHeader())
	check("debit", debitFile.IATBatches[0].GetHeader())
}
