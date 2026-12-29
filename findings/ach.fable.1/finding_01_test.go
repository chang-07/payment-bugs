package ach

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// Iterator.NextEntry must return every entry exactly once, with all of its
// addenda records attached, even when an entry has several addenda.
func TestFinding01_IteratorEntryWithMultipleAddenda(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.StandardEntryClassCode = CTX
	bh.CompanyName = "Payee Name"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = "ACH CTX"
	bh.EffectiveEntryDate = "260105"
	bh.ODFIIdentification = "12104288"

	batch := NewBatchCTX(bh)
	const entries, addendaPerEntry = 2, 3
	for i := 1; i <= entries; i++ {
		e := NewEntryDetail()
		e.TransactionCode = CheckingDebit
		e.SetRDFI("231380104")
		e.DFIAccountNumber = "12345678"
		e.Amount = 1000 * i
		e.IdentificationNumber = "45689033"
		e.SetCATXAddendaRecords(addendaPerEntry)
		e.SetCATXReceivingCompany("Receiver Company")
		e.DiscretionaryData = "01"
		e.SetTraceNumber(bh.ODFIIdentification, i)
		for j := 1; j <= addendaPerEntry; j++ {
			a := NewAddenda05()
			a.PaymentRelatedInformation = fmt.Sprintf("invoice %d-%d", i, j)
			a.SequenceNumber = j
			a.EntryDetailSequenceNumber = i
			e.AddAddenda05(a)
		}
		e.AddendaRecordIndicator = 1
		batch.AddEntry(e)
	}
	if err := batch.Create(); err != nil {
		t.Fatalf("batch create: %v", err)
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
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("file create: %v", err)
	}
	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("write: %v", err)
	}

	iter := NewIterator(strings.NewReader(buf.String()))
	seen := map[string]int{}
	total := 0
	for {
		_, ed, err := iter.NextEntry()
		if err != nil {
			t.Fatalf("NextEntry: %v", err)
		}
		if ed == nil {
			break
		}
		total++
		if total > 50 {
			t.Fatal("iterator does not terminate")
		}
		seen[ed.TraceNumber]++
		if len(ed.Addenda05) != addendaPerEntry {
			t.Errorf("entry %s returned with %d addenda, want %d", ed.TraceNumber, len(ed.Addenda05), addendaPerEntry)
		}
	}
	if total != entries {
		t.Errorf("iterator returned %d entries, file has %d", total, entries)
	}
	for trace, n := range seen {
		if n != 1 {
			t.Errorf("entry %s was returned %d times", trace, n)
		}
	}
}
