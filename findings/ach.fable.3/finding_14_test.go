package ach

import (
	"testing"
)

func finding14FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "190816"
	fh.FileCreationTime = "1055"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	return fh
}

func finding14IATBatchHeader(serviceClassCode int, effectiveEntryDate string) *IATBatchHeader {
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

func finding14IATEntry(seq int, transactionCode int, amount int) *IATEntryDetail {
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

func finding14File(t *testing.T, effectiveEntryDate string, seq int, amount int) *File {
	t.Helper()

	batch := NewIATBatch(finding14IATBatchHeader(CreditsOnly, effectiveEntryDate))
	batch.AddEntry(finding14IATEntry(seq, CheckingCredit, amount))
	if err := batch.Create(); err != nil {
		t.Fatalf("test setup: batch.Create: %v", err)
	}

	file := NewFile().SetHeader(finding14FileHeader())
	file.AddIATBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("test setup: file.Create: %v", err)
	}
	return file
}

// Two IAT batches with different Effective Entry Dates are different batches:
// their entries settle on different days. MergeFiles must not move an entry
// into a batch with another Effective Entry Date.
func TestFinding14_MergeFilesKeepsIATEffectiveEntryDates(t *testing.T) {
	first := finding14File(t, "190817", 1, 100000)
	second := finding14File(t, "190820", 2, 250000)

	merged, err := MergeFiles([]*File{first, second})
	if err != nil {
		t.Fatalf("MergeFiles: %v", err)
	}

	// amount -> effective entry date of the batch that now holds the entry
	got := make(map[int]string)
	for _, file := range merged {
		for _, batch := range file.IATBatches {
			for _, entry := range batch.GetEntries() {
				got[entry.Amount] = batch.GetHeader().EffectiveEntryDate
			}
		}
	}

	if len(got) != 2 {
		t.Fatalf("found %d entries after the merge, want 2", len(got))
	}
	if got[100000] != "190817" {
		t.Errorf("entry of the first file is now in a batch with EffectiveEntryDate=%q, want %q", got[100000], "190817")
	}
	if got[250000] != "190820" {
		t.Errorf("entry of the second file is now in a batch with EffectiveEntryDate=%q, want %q", got[250000], "190820")
	}
}
