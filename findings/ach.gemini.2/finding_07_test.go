package ach

import (
	"bytes"
	"testing"
)

func TestFinding07_IteratorMultipleAddenda05SingleEntry(t *testing.T) {
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "260115"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	bh := NewBatchHeader()
	bh.ServiceClassCode = CreditsOnly
	bh.CompanyName = "My Company"
	bh.CompanyIdentification = "121042882"
	bh.StandardEntryClassCode = CTX
	bh.CompanyEntryDescription = "PAYMENT"
	bh.EffectiveEntryDate = "260115"
	bh.ODFIIdentification = "12104288"

	ed := NewEntryDetail()
	ed.TransactionCode = CheckingCredit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "123456789"
	ed.Amount = 50000
	ed.SetCATXAddendaRecords(3)
	ed.AddendaRecordIndicator = 1
	ed.SetCATXReceivingCompany("Receiver Co")
	ed.SetTraceNumber(bh.ODFIIdentification, 1)

	for _, info := range []string{"INVOICE 1", "INVOICE 2", "INVOICE 3"} {
		a := NewAddenda05()
		a.PaymentRelatedInformation = info
		ed.AddAddenda05(a)
	}

	batch := NewBatchCTX(bh)
	batch.AddEntry(ed)
	if err := batch.Create(); err != nil {
		t.Fatalf("batch.Create() failed: %v", err)
	}

	file := NewFile()
	file.SetHeader(fh)
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("file.Create() failed: %v", err)
	}

	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("Write() failed: %v", err)
	}

	it := NewIterator(&buf)
	var entries []*EntryDetail
	for {
		_, gotED, err := it.NextEntry()
		if err != nil {
			t.Fatalf("NextEntry() failed: %v", err)
		}
		if gotED == nil {
			break
		}
		entries = append(entries, gotED)
	}

	if len(entries) != 1 {
		t.Fatalf("Iterator yielded %d entries, want 1", len(entries))
	}
	if len(entries[0].Addenda05) != 3 {
		t.Errorf("entry has %d Addenda05 records, want 3", len(entries[0].Addenda05))
	}
}
