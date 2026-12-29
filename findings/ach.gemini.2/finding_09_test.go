package ach

import (
	"testing"
)

func TestFinding09_FileValidateChecksIATAndADVBatches(t *testing.T) {
	newFH := func() FileHeader {
		fh := NewFileHeader()
		fh.ImmediateDestination = "231380104"
		fh.ImmediateOrigin = "121042882"
		fh.FileCreationDate = "260115"
		fh.FileCreationTime = "1200"
		fh.ImmediateDestinationName = "Federal Reserve Bank"
		fh.ImmediateOriginName = "My Bank Name"
		return fh
	}

	t.Run("IAT batch validation", func(t *testing.T) {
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
		bh.EffectiveEntryDate = "260115"
		bh.ODFIIdentification = "12104288"
		bh.OriginatorStatusCode = 1

		ed := NewIATEntryDetail()
		ed.TransactionCode = CheckingCredit
		ed.SetRDFI("231380104")
		ed.AddendaRecords = 7
		ed.DFIAccountNumber = "123456789"
		ed.Amount = 10000
		ed.AddendaRecordIndicator = 1
		ed.SetTraceNumber(bh.ODFIIdentification, 1)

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

		file := NewFile()
		file.SetHeader(newFH())
		file.AddIATBatch(batch)
		if err := file.Create(); err != nil {
			t.Fatalf("file.Create() failed: %v", err)
		}
		if err := file.Validate(); err != nil {
			t.Fatalf("initial IAT file should validate: %v", err)
		}

		// Corrupt an IAT batch field that ValidateTotals() does not check
		file.IATBatches[0].Header.ISODestinationCountryCode = "ZZ"
		if err := file.IATBatches[0].Validate(); err == nil {
			t.Fatalf("expected IATBatch.Validate() to fail for invalid country code")
		}
		if err := file.Validate(); err == nil {
			t.Errorf("File.Validate() should fail when an IATBatch is invalid, got nil")
		}
	})

	t.Run("ADV batch validation", func(t *testing.T) {
		bh := NewBatchHeader()
		bh.ServiceClassCode = AutomatedAccountingAdvices
		bh.CompanyName = "ACH Operator"
		bh.CompanyIdentification = "121042882"
		bh.StandardEntryClassCode = ADV
		bh.CompanyEntryDescription = "ADVICE"
		bh.EffectiveEntryDate = "260115"
		bh.OriginatorStatusCode = 0
		bh.ODFIIdentification = "12104288"

		e := NewADVEntryDetail()
		e.TransactionCode = CreditForDebitsOriginated
		e.SetRDFI("231380104")
		e.DFIAccountNumber = "123456789"
		e.Amount = 10000
		e.AdviceRoutingNumber = "121042882"
		e.IndividualName = "Receiver Bank"
		e.ACHOperatorRoutingNumber = "01100001"
		e.JulianDay = 15
		e.SequenceNumber = 1

		batch := NewBatchADV(bh)
		batch.AddADVEntry(e)
		if err := batch.Create(); err != nil {
			t.Fatalf("BatchADV.Create() failed: %v", err)
		}

		file := NewFile()
		file.SetHeader(newFH())
		file.AddBatch(batch)
		if err := file.Create(); err != nil {
			t.Fatalf("file.Create() failed: %v", err)
		}
		if err := file.Validate(); err != nil {
			t.Fatalf("initial ADV file should validate: %v", err)
		}

		// Corrupt an ADV batch field that ValidateTotals() does not check
		file.Batches[0].GetHeader().OriginatorStatusCode = 1
		if err := file.Batches[0].Validate(); err == nil {
			t.Fatalf("expected BatchADV.Validate() to fail for OriginatorStatusCode=1")
		}
		if err := file.Validate(); err == nil {
			t.Errorf("File.Validate() should fail when an ADV Batch is invalid, got nil")
		}
	})
}
