package ach

import (
	"testing"
)

func TestFinding19_SegmentFilePreservesIATBatchHeaderFields(t *testing.T) {
	file := NewFile()
	file.SetHeader(mockFileHeader())

	bh := mockIATBatchHeaderFF()
	bh.ServiceClassCode = MixedDebitsAndCredits
	bh.ForeignExchangeIndicator = "FV"
	bh.ForeignExchangeReferenceIndicator = 1
	bh.ForeignExchangeReference = "FXREF1234567890"
	bh.EffectiveEntryDate = "240715"
	bh.SettlementDate = "197"
	bh.OriginatorStatusCode = 1

	attachMandatoryAddenda := func(ed *IATEntryDetail) {
		ed.Addenda10 = mockAddenda10()
		ed.Addenda11 = mockAddenda11()
		ed.Addenda12 = mockAddenda12()
		ed.Addenda13 = mockAddenda13()
		ed.Addenda14 = mockAddenda14()
		ed.Addenda15 = mockAddenda15()
		ed.Addenda16 = mockAddenda16()
	}

	creditEntry := mockIATEntryDetail()
	creditEntry.TransactionCode = CheckingCredit
	creditEntry.SetTraceNumber(bh.ODFIIdentification, 1)
	attachMandatoryAddenda(creditEntry)

	debitEntry := mockIATEntryDetail()
	debitEntry.TransactionCode = CheckingDebit
	debitEntry.SetTraceNumber(bh.ODFIIdentification, 2)
	attachMandatoryAddenda(debitEntry)

	iatBatch := NewIATBatch(bh)
	iatBatch.AddEntry(creditEntry)
	iatBatch.AddEntry(debitEntry)
	if err := iatBatch.Create(); err != nil {
		t.Fatalf("iatBatch.Create() failed: %v", err)
	}

	file.AddIATBatch(iatBatch)
	if err := file.Create(); err != nil {
		t.Fatalf("file.Create() failed: %v", err)
	}

	creditFile, debitFile, err := file.SegmentFile(nil)
	if err != nil {
		t.Fatalf("file.SegmentFile() failed: %v", err)
	}

	if len(creditFile.IATBatches) != 1 || len(debitFile.IATBatches) != 1 {
		t.Fatalf("expected 1 credit and 1 debit IAT batch, got %d and %d", len(creditFile.IATBatches), len(debitFile.IATBatches))
	}

	for name, segmented := range map[string]*IATBatchHeader{
		"credit": creditFile.IATBatches[0].GetHeader(),
		"debit":  debitFile.IATBatches[0].GetHeader(),
	} {
		if segmented.EffectiveEntryDate != bh.EffectiveEntryDate {
			t.Errorf("%s segmented IATBatchHeader.EffectiveEntryDate = %q, want %q", name, segmented.EffectiveEntryDate, bh.EffectiveEntryDate)
		}
		if segmented.ForeignExchangeReference != bh.ForeignExchangeReference {
			t.Errorf("%s segmented IATBatchHeader.ForeignExchangeReference = %q, want %q", name, segmented.ForeignExchangeReference, bh.ForeignExchangeReference)
		}
	}
}
