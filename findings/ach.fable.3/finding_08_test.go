package ach

import (
	"bytes"
	"fmt"
	"testing"
)

// The Iterator must return every entry of a file exactly once, also when an
// entry is followed by several addenda records.
func TestFinding08_IteratorReturnsEntryWithSeveralAddendaOnce(t *testing.T) {
	const addendaPerEntry = 2

	bh := NewBatchHeader()
	bh.ServiceClassCode = CreditsOnly
	bh.StandardEntryClassCode = CTX
	bh.CompanyName = "Payee Name"
	bh.CompanyIdentification = "231380104"
	bh.CompanyEntryDescription = "ACH CTX"
	bh.ODFIIdentification = "23138010"
	bh.EffectiveEntryDate = "190816"

	batch := NewBatchCTX(bh)
	for n := 1; n <= 2; n++ {
		ed := NewEntryDetail()
		ed.TransactionCode = CheckingCredit
		ed.SetRDFI("121042882")
		ed.DFIAccountNumber = "744-5678-99"
		ed.Amount = 25000
		ed.IdentificationNumber = "45689033"
		ed.IndividualName = fmt.Sprintf("%04d%-16s  ", addendaPerEntry, "Receiver Company")
		ed.DiscretionaryData = "01"
		ed.AddendaRecordIndicator = 1
		ed.SetTraceNumber(bh.ODFIIdentification, n)
		for i := 0; i < addendaPerEntry; i++ {
			addenda05 := NewAddenda05()
			addenda05.PaymentRelatedInformation = fmt.Sprintf("Invoice %d for entry %d", i+1, n)
			ed.AddAddenda05(addenda05)
		}
		batch.AddEntry(ed)
	}
	if err := batch.Create(); err != nil {
		t.Fatalf("test setup: batch.Create: %v", err)
	}

	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "190816"
	fh.FileCreationTime = "1055"
	fh.ImmediateDestinationName = "Federal Reserve Bank"
	fh.ImmediateOriginName = "My Bank Name"

	file := NewFile().SetHeader(fh)
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("test setup: file.Create: %v", err)
	}

	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("test setup: writing file: %v", err)
	}

	// Sanity check: the normal Reader sees two entries with two addenda each.
	read, err := NewReader(bytes.NewReader(buf.Bytes())).Read()
	if err != nil {
		t.Fatalf("test setup: reading file: %v", err)
	}
	if n := len(read.Batches[0].GetEntries()); n != 2 {
		t.Fatalf("test setup: reader found %d entries", n)
	}

	iter := NewIterator(bytes.NewReader(buf.Bytes()))

	seen := make(map[string]int)
	total := 0
	amount := 0
	for i := 0; i < 100; i++ {
		_, entry, err := iter.NextEntry()
		if err != nil {
			t.Fatalf("NextEntry: %v", err)
		}
		if entry == nil {
			break
		}
		total++
		amount += entry.Amount
		seen[entry.TraceNumber]++

		if len(entry.Addenda05) != addendaPerEntry {
			t.Errorf("entry %s returned with %d Addenda05 records, want %d", entry.TraceNumber, len(entry.Addenda05), addendaPerEntry)
		}
	}

	if total != 2 {
		t.Errorf("Iterator returned %d entries, want 2", total)
	}
	if amount != 50000 {
		t.Errorf("sum of the amounts returned by the Iterator is %d, want 50000", amount)
	}
	for trace, count := range seen {
		if count != 1 {
			t.Errorf("entry %s was returned %d times", trace, count)
		}
	}
}
