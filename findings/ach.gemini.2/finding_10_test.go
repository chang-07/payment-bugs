package ach

import (
	"testing"
)

func TestFinding10_SegmentFilePreservesIATBatchHeaderFields(t *testing.T) {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260115"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	bh := NewIATBatchHeader()
	bh.ServiceClassCode = MixedDebitsAndCredits
	bh.ForeignExchangeIndicator = "FV"
	bh.ForeignExchangeReferenceIndicator = 1
	bh.ForeignExchangeReference = "1.2500"
	bh.ISODestinationCountryCode = "US"
	bh.OriginatorIdentification = "121042882"
	bh.StandardEntryClassCode = IAT
	bh.CompanyEntryDescription = "PAYROLL"
	bh.ISOOriginatingCurrencyCode = "EUR"
	bh.ISODestinationCurrencyCode = "USD"
	bh.EffectiveEntryDate = "260120"
	bh.OriginatorStatusCode = 1
	bh.ODFIIdentification = "12104288"

	newEntry := func(txCode, seq int) *IATEntryDetail {
		ed := NewIATEntryDetail()
		ed.TransactionCode = txCode
		ed.SetRDFI("231380104")
		ed.AddendaRecords = 7
		ed.DFIAccountNumber = "123456789"
		ed.Amount = 10000
		ed.AddendaRecordIndicator = 1
		ed.SetTraceNumber(bh.ODFIIdentification, seq)

		ed.Addenda10 = NewAddenda10()
		ed.Addenda10.TransactionTypeCode = "ANN"
		ed.Addenda10.ForeignPaymentAmount = 10000
		ed.Addenda10.Name = "Receiver Name"

		ed.Addenda11 = NewAddenda11()
		ed.Addenda11.OriginatorName = "Originator Name"
		ed.Addenda11.OriginatorStreetAddress = "123 Main St"

		ed.Addenda12 = NewAddenda12()
		ed.Addenda12.OriginatorCityStateProvince = "New York*NY\\"
		ed.Addenda12.OriginatorCountryPostalCode = "US*10001\\"

		ed.Addenda13 = NewAddenda13()
		ed.Addenda13.ODFIName = "Originating Bank"
		ed.Addenda13.ODFIIDNumberQualifier = "01"
		ed.Addenda13.ODFIIdentification = "121042882"
		ed.Addenda13.ODFIBranchCountryCode = "US"

		ed.Addenda14 = NewAddenda14()
		ed.Addenda14.RDFIName = "Receiving Bank"
		ed.Addenda14.RDFIIDNumberQualifier = "01"
		ed.Addenda14.RDFIIdentification = "231380104"
		ed.Addenda14.RDFIBranchCountryCode = "US"

		ed.Addenda15 = NewAddenda15()
		ed.Addenda15.ReceiverStreetAddress = "456 Oak Ave"

		ed.Addenda16 = NewAddenda16()
		ed.Addenda16.ReceiverCityStateProvince = "Chicago*IL\\"
		ed.Addenda16.ReceiverCountryPostalCode = "US*60601\\"
		return ed
	}

	batch := NewIATBatch(bh)
	batch.AddEntry(newEntry(CheckingCredit, 1))
	batch.AddEntry(newEntry(CheckingDebit, 2))
	if err := batch.Create(); err != nil {
		t.Fatalf("IATBatch.Create() failed: %v", err)
	}

	file := NewFile()
	file.SetHeader(fh)
	file.AddIATBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("file.Create() failed: %v", err)
	}

	creditFile, debitFile, err := file.SegmentFile(nil)
	if err != nil {
		t.Fatalf("SegmentFile() failed: %v", err)
	}

	for name, seg := range map[string]*File{"credit": creditFile, "debit": debitFile} {
		if len(seg.IATBatches) != 1 {
			t.Fatalf("%s file has %d IATBatches, want 1", name, len(seg.IATBatches))
		}
		gotHeader := seg.IATBatches[0].GetHeader()
		if gotHeader.EffectiveEntryDate != "260120" {
			t.Errorf("%s IATBatchHeader EffectiveEntryDate = %q, want %q", name, gotHeader.EffectiveEntryDate, "260120")
		}
		if gotHeader.ForeignExchangeReference != "1.2500" {
			t.Errorf("%s IATBatchHeader ForeignExchangeReference = %q, want %q", name, gotHeader.ForeignExchangeReference, "1.2500")
		}
		if gotHeader.OriginatorStatusCode != 1 {
			t.Errorf("%s IATBatchHeader OriginatorStatusCode = %d, want 1", name, gotHeader.OriginatorStatusCode)
		}
	}
}
