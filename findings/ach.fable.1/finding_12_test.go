package ach

import (
	"bytes"
	"strings"
	"testing"
)

func finding12IATEntry(odfi string, seq int, code int) *IATEntryDetail {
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

func finding12IATHeader(serviceClassCode int) *IATBatchHeader {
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

func finding12FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260105"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	return fh
}

// ValidateOpts.CustomReturnCodes allows return codes outside of the standard
// list (for example R97). The option must also work for returned IAT entries.
func TestFinding12_ReaderCustomReturnCodesForIATReturn(t *testing.T) {
	bh := finding12IATHeader(CreditsOnly)
	entry := finding12IATEntry(bh.ODFIIdentification, 1, CheckingReturnNOCCredit)
	entry.Category = CategoryReturn
	entry.AddendaRecords = 8

	a99 := NewAddenda99()
	a99.ReturnCode = "R01"
	a99.OriginalTrace = "231380100000001"
	a99.OriginalDFI = "12104288"
	a99.IATPaymentAmount("0000100000")
	a99.IATAddendaInformation("Authorization Revoked")
	a99.TraceNumber = entry.TraceNumber
	entry.Addenda99 = a99

	batch := NewIATBatch(bh)
	batch.AddEntry(entry)
	if err := batch.Create(); err != nil {
		t.Fatalf("IAT batch create: %v", err)
	}
	file := NewFile()
	file.SetHeader(finding12FileHeader())
	file.AddIATBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("file create: %v", err)
	}
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("write: %v", err)
	}

	// The standard return file must read fine.
	if _, err := NewReader(strings.NewReader(buf.String())).Read(); err != nil {
		t.Fatalf("reading IAT return with R01: %v", err)
	}
	if strings.Count(buf.String(), "799R01") != 1 {
		t.Fatalf("bad test setup, no return addenda found:\n%s", buf.String())
	}

	// Same file with a non-standard return code.
	custom := strings.Replace(buf.String(), "799R01", "799R97", 1)

	r := NewReader(strings.NewReader(custom))
	r.SetValidation(&ValidateOpts{CustomReturnCodes: true})
	got, err := r.Read()
	if err != nil {
		t.Fatalf("CustomReturnCodes is set but the IAT return was rejected: %v", err)
	}
	if len(got.IATBatches) != 1 || len(got.IATBatches[0].Entries) != 1 {
		t.Fatalf("expected one IAT batch with one entry")
	}
	e := got.IATBatches[0].Entries[0]
	if e.Addenda99 == nil || e.Addenda99.ReturnCode != "R97" {
		t.Errorf("return addenda was not read: %#v", e.Addenda99)
	}
}
