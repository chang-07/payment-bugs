package ach

import (
	"bytes"
	"testing"
)

// The Iterator must return each entry once, with all of its addenda records attached.
func TestFinding06_IteratorMultipleAddenda(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = MixedDebitsAndCredits
	bh.CompanyName = "Name"
	bh.CompanyIdentification = "121042882"
	bh.StandardEntryClassCode = CTX
	bh.CompanyEntryDescription = "PAYMENT"
	bh.EffectiveEntryDate = "300102"
	bh.ODFIIdentification = "12104288"

	ed := NewEntryDetail()
	ed.TransactionCode = CheckingCredit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "12345678"
	ed.Amount = 5000
	ed.IdentificationNumber = "ID1"
	ed.SetCATXAddendaRecords(3)
	ed.SetCATXReceivingCompany("Receiver")
	ed.SetTraceNumber(bh.ODFIIdentification, 1)
	for i := 0; i < 3; i++ {
		a := NewAddenda05()
		a.PaymentRelatedInformation = "INFO"
		ed.AddAddenda05(a)
	}
	ed.AddendaRecordIndicator = 1

	batch := NewBatchCTX(bh)
	batch.AddEntry(ed)
	if err := batch.Create(); err != nil {
		t.Fatal(err)
	}

	fh := NewFileHeader()
	fh.ImmediateOrigin = "121042882"
	fh.ImmediateDestination = "231380104"
	fh.FileCreationDate = "300101"
	fh.FileCreationTime = "1200"
	file := NewFile().SetHeader(fh)
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatal(err)
	}

	iter := NewIterator(&buf)
	var seen []*EntryDetail
	for {
		h, e, err := iter.NextEntry()
		if err != nil {
			t.Fatal(err)
		}
		if h == nil && e == nil {
			break
		}
		seen = append(seen, e)
	}
	if len(seen) != 1 {
		t.Fatalf("iterator returned %d entries, want 1", len(seen))
	}
	if n := len(seen[0].Addenda05); n != 3 {
		t.Errorf("entry has %d Addenda05 records, want 3", n)
	}
}
