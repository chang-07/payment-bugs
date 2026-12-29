package ach

import "testing"

func finding11IATEntry(odfi string, seq int, code int) *IATEntryDetail {
	e := NewIATEntryDetail()
	e.TransactionCode = code
	e.SetRDFI("121042882")
	e.AddendaRecords = 7
	e.DFIAccountNumber = "123456789"
	e.Amount = 100000
	e.SetTraceNumber(odfi, seq)
	e.Category = CategoryForward

	a10 := NewAddenda10()
	a10.TransactionTypeCode = "ANN"
	a10.ForeignPaymentAmount = 100000
	a10.ForeignTraceNumber = "928383-23938"
	a10.Name = "BEK Enterprises"
	a10.EntryDetailSequenceNumber = seq
	e.Addenda10 = a10

	a11 := NewAddenda11()
	a11.OriginatorName = "BEK Solutions"
	a11.OriginatorStreetAddress = "15 West Place Street"
	a11.EntryDetailSequenceNumber = seq
	e.Addenda11 = a11

	a12 := NewAddenda12()
	a12.OriginatorCityStateProvince = "JacobsTown*PA\\"
	a12.OriginatorCountryPostalCode = "US*19305\\"
	a12.EntryDetailSequenceNumber = seq
	e.Addenda12 = a12

	a13 := NewAddenda13()
	a13.ODFIName = "Wells Fargo"
	a13.ODFIIDNumberQualifier = "01"
	a13.ODFIIdentification = "121042882"
	a13.ODFIBranchCountryCode = "US"
	a13.EntryDetailSequenceNumber = seq
	e.Addenda13 = a13

	a14 := NewAddenda14()
	a14.RDFIName = "Citadel Bank"
	a14.RDFIIDNumberQualifier = "01"
	a14.RDFIIdentification = "231380104"
	a14.RDFIBranchCountryCode = "US"
	a14.EntryDetailSequenceNumber = seq
	e.Addenda14 = a14

	a15 := NewAddenda15()
	a15.ReceiverIDNumber = "987465493213987"
	a15.ReceiverStreetAddress = "2121 Front Street"
	a15.EntryDetailSequenceNumber = seq
	e.Addenda15 = a15

	a16 := NewAddenda16()
	a16.ReceiverCityStateProvince = "LetterTown*AB\\"
	a16.ReceiverCountryPostalCode = "CA*80014\\"
	a16.EntryDetailSequenceNumber = seq
	e.Addenda16 = a16
	return e
}

func finding11IATHeader(serviceClassCode int) *IATBatchHeader {
	bh := NewIATBatchHeader()
	bh.ServiceClassCode = serviceClassCode
	bh.ForeignExchangeIndicator = "FF"
	bh.ForeignExchangeReferenceIndicator = 3
	bh.ISODestinationCountryCode = "US"
	bh.OriginatorIdentification = "123456789"
	bh.StandardEntryClassCode = IAT
	bh.CompanyEntryDescription = "TRADEPAYMT"
	bh.ISOOriginatingCurrencyCode = "CAD"
	bh.ISODestinationCurrencyCode = "USD"
	bh.ODFIIdentification = "23138010"
	bh.EffectiveEntryDate = "260105"
	return bh
}

func finding11FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260105"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	return fh
}

// SegmentFile splits a mixed IAT batch into a credit file and a debit file.
// Both new batches must settle on the same day as the original batch, so the
// Effective Entry Date of the batch header has to be kept.
func TestFinding11_SegmentFileKeepsIATEffectiveEntryDate(t *testing.T) {
	bh := finding11IATHeader(MixedDebitsAndCredits)
	batch := NewIATBatch(bh)
	batch.AddEntry(finding11IATEntry(bh.ODFIIdentification, 1, CheckingCredit))
	batch.AddEntry(finding11IATEntry(bh.ODFIIdentification, 2, CheckingDebit))
	if err := batch.Create(); err != nil {
		t.Fatalf("IAT batch create: %v", err)
	}

	file := NewFile()
	file.SetHeader(finding11FileHeader())
	file.AddIATBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("file create: %v", err)
	}

	creditFile, debitFile, err := file.SegmentFile(nil)
	if err != nil {
		t.Fatalf("SegmentFile: %v", err)
	}
	if len(creditFile.IATBatches) != 1 || len(debitFile.IATBatches) != 1 {
		t.Fatalf("expected one IAT batch in each file, got credit=%d debit=%d",
			len(creditFile.IATBatches), len(debitFile.IATBatches))
	}

	if got := creditFile.IATBatches[0].Header.EffectiveEntryDate; got != "260105" {
		t.Errorf("credit file IAT batch EffectiveEntryDate = %q, want %q", got, "260105")
	}
	if got := debitFile.IATBatches[0].Header.EffectiveEntryDate; got != "260105" {
		t.Errorf("debit file IAT batch EffectiveEntryDate = %q, want %q", got, "260105")
	}
	if got := creditFile.IATBatches[0].Header.String()[69:75]; got != "260105" {
		t.Errorf("credit file IAT batch header record has effective entry date %q, want %q", got, "260105")
	}
	if got := debitFile.IATBatches[0].Header.String()[69:75]; got != "260105" {
		t.Errorf("debit file IAT batch header record has effective entry date %q, want %q", got, "260105")
	}
}
