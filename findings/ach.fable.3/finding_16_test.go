package ach

import (
	"bytes"
	"testing"
)

func finding16FileHeader() FileHeader {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "190816"
	fh.FileCreationTime = "1055"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"
	return fh
}

func finding16IATBatchHeader(serviceClassCode int, effectiveEntryDate string) *IATBatchHeader {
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

func finding16IATEntry(seq int, transactionCode int, amount int) *IATEntryDetail {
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

func finding16ReturnFile(t *testing.T, returnCode string, opts *ValidateOpts) []byte {
	t.Helper()

	entry := finding16IATEntry(1, CheckingReturnNOCCredit, 100000)
	entry.Category = CategoryReturn
	entry.AddendaRecords = 8

	addenda99 := NewAddenda99()
	addenda99.ReturnCode = returnCode
	addenda99.OriginalTrace = "231380100000001"
	addenda99.OriginalDFI = "12104288"
	addenda99.IATPaymentAmount("0000100000")
	addenda99.IATAddendaInformation("Authorization Revoked")
	addenda99.TraceNumber = "231380100000001"
	addenda99.SetValidation(opts)
	entry.Addenda99 = addenda99

	batch := NewIATBatch(finding16IATBatchHeader(CreditsOnly, "190817"))
	batch.SetValidation(opts)
	batch.AddEntry(entry)
	if err := batch.Create(); err != nil {
		t.Fatalf("test setup: batch.Create with return code %s: %v", returnCode, err)
	}

	file := NewFile().SetHeader(finding16FileHeader())
	file.SetValidation(opts)
	file.AddIATBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("test setup: file.Create with return code %s: %v", returnCode, err)
	}

	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("test setup: writing file with return code %s: %v", returnCode, err)
	}
	return buf.Bytes()
}

// ValidateOpts.CustomReturnCodes lets a Reader accept return codes that are not
// in the NACHA list. The option has to work for returns of IAT entries too.
func TestFinding16_ReaderCustomReturnCodesForIATReturn(t *testing.T) {
	opts := &ValidateOpts{CustomReturnCodes: true}

	// Control: the same file with a standard return code can be read.
	standard := NewReader(bytes.NewReader(finding16ReturnFile(t, "R01", opts)))
	standard.SetValidation(opts)
	if _, err := standard.Read(); err != nil {
		t.Fatalf("test setup: reading an IAT return with code R01: %v", err)
	}

	custom := NewReader(bytes.NewReader(finding16ReturnFile(t, "R97", opts)))
	custom.SetValidation(opts)
	file, err := custom.Read()
	if err != nil {
		t.Fatalf("Reader with CustomReturnCodes rejected an IAT return with code R97: %v", err)
	}
	if len(file.IATBatches) != 1 || len(file.IATBatches[0].Entries) != 1 {
		t.Fatalf("unexpected file contents: %d IAT batches", len(file.IATBatches))
	}
	addenda99 := file.IATBatches[0].Entries[0].Addenda99
	if addenda99 == nil {
		t.Fatal("the Addenda99 record of the IAT return was lost")
	}
	if addenda99.ReturnCode != "R97" {
		t.Errorf("ReturnCode=%q, want %q", addenda99.ReturnCode, "R97")
	}
}
