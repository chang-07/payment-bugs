package ach

import "testing"

// SegmentFile must keep the IAT batch header's effective entry date and foreign exchange
// reference. Both are carried over for domestic batches, but dropped for IAT batches.
func TestFinding11_SegmentFileKeepsIATBatchHeaderFields(t *testing.T) {
	iat := IATBatch{}
	iat.SetHeader(mockIATBatchHeaderFF())
	iat.Header.ServiceClassCode = MixedDebitsAndCredits
	credit := mockIATEntryDetailWithAddendas()
	debitEntry := mockIATEntryDetailWithAddendas()
	debitEntry.TransactionCode = CheckingDebit
	debitEntry.SetTraceNumber(iat.Header.ODFIIdentification, 2)
	iat.AddEntry(credit)
	iat.AddEntry(debitEntry)
	if err := iat.build(); err != nil {
		t.Fatal(err)
	}
	iat.Header.EffectiveEntryDate = "300102"
	iat.Header.ForeignExchangeReference = "123456789"
	if err := iat.build(); err != nil {
		t.Fatal(err)
	}

	file := NewFile().SetHeader(mockFileHeader())
	file.AddIATBatch(iat)
	if err := file.Create(); err != nil {
		t.Fatal(err)
	}

	creditFile, debitFile, err := file.SegmentFile(nil)
	if err != nil {
		t.Fatal(err)
	}

	var seg []IATBatch
	for _, f := range []*File{creditFile, debitFile} {
		if f != nil {
			seg = append(seg, f.IATBatches...)
		}
	}
	if len(seg) == 0 {
		t.Fatal("no IAT batches in segmented files")
	}
	for _, b := range seg {
		if got := b.Header.EffectiveEntryDate; got != "300102" {
			t.Errorf("EffectiveEntryDate=%q, want 300102", got)
		}
		if got := b.Header.ForeignExchangeReference; got != "123456789" {
			t.Errorf("ForeignExchangeReference=%q, want 123456789", got)
		}
	}
}
