package ach

import (
	"testing"
)

func TestFinding18_IATBatchHeaderEqualAndMergePreserveEffectiveEntryDate(t *testing.T) {
	newIATFile := func(eed string, seq int) *File {
		fh := NewFileHeader()
		fh.ImmediateDestination = "231380104"
		fh.ImmediateOrigin = "121042882"
		fh.FileCreationDate = "260115"
		fh.FileCreationTime = "1200"
		fh.ImmediateDestinationName = "Federal Reserve Bank"
		fh.ImmediateOriginName = "My Bank Name"

		bh := NewIATBatchHeader()
		bh.ServiceClassCode = MixedDebitsAndCredits
		bh.ForeignExchangeIndicator = "FF"
		bh.ForeignExchangeReferenceIndicator = 3
		bh.ISODestinationCountryCode = "US"
		bh.OriginatorIdentification = "121042882"
		bh.StandardEntryClassCode = IAT
		bh.CompanyEntryDescription = "PAYROLL"
		bh.ISOOriginatingCurrencyCode = "USD"
		bh.ISODestinationCurrencyCode = "USD"
		bh.EffectiveEntryDate = eed
		bh.OriginatorStatusCode = 1
		bh.ODFIIdentification = "12104288"

		ed := NewIATEntryDetail()
		ed.TransactionCode = CheckingCredit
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

		batch := NewIATBatch(bh)
		batch.AddEntry(ed)
		if err := batch.Create(); err != nil {
			t.Fatalf("IATBatch.Create() failed: %v", err)
		}

		f := NewFile()
		f.SetHeader(fh)
		f.AddIATBatch(batch)
		if err := f.Create(); err != nil {
			t.Fatalf("file.Create() failed: %v", err)
		}
		return f
	}

	f1 := newIATFile("260115", 1)
	f2 := newIATFile("260120", 2)

	if f1.IATBatches[0].Header.Equal(f2.IATBatches[0].Header) {
		t.Errorf("IATBatchHeader.Equal() returned true for different EffectiveEntryDates (%q vs %q)", "260115", "260120")
	}

	merged, err := MergeFiles([]*File{f1, f2})
	if err != nil {
		t.Fatalf("MergeFiles() failed: %v", err)
	}
	if len(merged) != 1 {
		t.Fatalf("expected 1 merged file, got %d", len(merged))
	}
	if len(merged[0].IATBatches) != 2 {
		t.Errorf("expected 2 separate IATBatches for different EffectiveEntryDates, got %d", len(merged[0].IATBatches))
	}
}
