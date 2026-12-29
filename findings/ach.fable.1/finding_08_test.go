package ach

import "testing"

func finding08IATFile(t *testing.T, effectiveEntryDate string, seq int) *File {
	t.Helper()

	bh := NewIATBatchHeader()
	bh.ServiceClassCode = CreditsOnly
	bh.ForeignExchangeIndicator = "FF"
	bh.ForeignExchangeReferenceIndicator = 3
	bh.ISODestinationCountryCode = "US"
	bh.OriginatorIdentification = "123456789"
	bh.StandardEntryClassCode = IAT
	bh.CompanyEntryDescription = "TRADEPAYMT"
	bh.ISOOriginatingCurrencyCode = "CAD"
	bh.ISODestinationCurrencyCode = "USD"
	bh.ODFIIdentification = "23138010"
	bh.EffectiveEntryDate = effectiveEntryDate

	e := NewIATEntryDetail()
	e.TransactionCode = CheckingCredit
	e.SetRDFI("121042882")
	e.AddendaRecords = 7
	e.DFIAccountNumber = "123456789"
	e.Amount = 100000
	e.SetTraceNumber(bh.ODFIIdentification, seq)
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

	batch := NewIATBatch(bh)
	batch.AddEntry(e)
	if err := batch.Create(); err != nil {
		t.Fatalf("IAT batch create: %v", err)
	}

	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260105"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	file := NewFile()
	file.SetHeader(fh)
	file.AddIATBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("file create: %v", err)
	}
	return file
}

// Two IAT batches that settle on different days (different Effective Entry
// Date) are different batches. Merging files must keep each entry with its own
// settlement date.
func TestFinding08_MergeKeepsIATEffectiveEntryDates(t *testing.T) {
	f1 := finding08IATFile(t, "260105", 1)
	f2 := finding08IATFile(t, "260212", 2)

	out, err := MergeFiles([]*File{f1, f2})
	if err != nil {
		t.Fatalf("MergeFiles: %v", err)
	}

	// trace number -> effective entry date of the batch that holds it
	got := map[string]string{}
	for _, f := range out {
		for _, b := range f.IATBatches {
			for _, e := range b.Entries {
				got[e.TraceNumber] = b.Header.EffectiveEntryDate
			}
		}
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 entries after merge, found %d", len(got))
	}
	want := map[string]string{
		"231380100000001": "260105",
		"231380100000002": "260212",
	}
	for trace, date := range want {
		if got[trace] != date {
			t.Errorf("entry %s is in a batch with EffectiveEntryDate %q, want %q", trace, got[trace], date)
		}
	}
}
