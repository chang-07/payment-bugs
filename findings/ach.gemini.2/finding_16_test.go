package ach

import (
	"testing"
)

func TestFinding16_IATBatchValidateRejectsMismatchedServiceClassAndTranCode(t *testing.T) {
	buildBatch := func(scc, txCode int) IATBatch {
		bh := NewIATBatchHeader()
		bh.ServiceClassCode = scc
		bh.ForeignExchangeIndicator = "FF"
		bh.ForeignExchangeReferenceIndicator = 3
		bh.ISODestinationCountryCode = "US"
		bh.OriginatorIdentification = "121042882"
		bh.StandardEntryClassCode = IAT
		bh.CompanyEntryDescription = "PAYROLL"
		bh.ISOOriginatingCurrencyCode = "USD"
		bh.ISODestinationCurrencyCode = "USD"
		bh.EffectiveEntryDate = "260115"
		bh.OriginatorStatusCode = 1
		bh.ODFIIdentification = "12104288"

		ed := NewIATEntryDetail()
		ed.TransactionCode = txCode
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
		return batch
	}

	t.Run("CreditsOnly batch with Debit entry", func(t *testing.T) {
		b := buildBatch(CreditsOnly, CheckingDebit)
		if err := b.Create(); err == nil {
			t.Errorf("IATBatch with ServiceClassCode=%d and TransactionCode=%d should fail validation", CreditsOnly, CheckingDebit)
		}
	})

	t.Run("DebitsOnly batch with Credit entry", func(t *testing.T) {
		b := buildBatch(DebitsOnly, CheckingCredit)
		if err := b.Create(); err == nil {
			t.Errorf("IATBatch with ServiceClassCode=%d and TransactionCode=%d should fail validation", DebitsOnly, CheckingCredit)
		}
	})
}
