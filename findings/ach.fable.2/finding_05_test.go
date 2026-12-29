package ach

import (
	"bytes"
	"fmt"
	"testing"
)

// Iterator.NextEntry must return each entry of a file exactly once, with all of its addenda.
func TestFinding05_IteratorReturnsEachMultiAddendaEntryOnce(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = CreditsOnly
	bh.StandardEntryClassCode = CTX
	bh.CompanyName = "ACME Corp"
	bh.CompanyIdentification = "121042882"
	bh.CompanyEntryDescription = "PAYROLL"
	bh.EffectiveEntryDate = "190816"
	bh.ODFIIdentification = "12104288"

	batch, err := NewBatch(bh)
	if err != nil {
		t.Fatal(err)
	}
	for seq := 1; seq <= 2; seq++ {
		entry := NewEntryDetail()
		entry.TransactionCode = CheckingCredit
		entry.SetRDFI("231380104")
		entry.DFIAccountNumber = "744-5678-99"
		entry.Amount = 100 * seq
		entry.IdentificationNumber = "45689033"
		entry.SetCATXAddendaRecords(3)
		entry.SetCATXReceivingCompany("Receiver Company")
		entry.SetTraceNumber("12104288", seq)
		entry.AddendaRecordIndicator = 1
		for a := 1; a <= 3; a++ {
			addenda05 := NewAddenda05()
			addenda05.PaymentRelatedInformation = fmt.Sprintf("Invoice %d-%d", seq, a)
			entry.AddAddenda05(addenda05)
		}
		batch.AddEntry(entry)
	}
	if err := batch.Create(); err != nil {
		t.Fatalf("test setup: %v", err)
	}

	file := NewFile()
	file.Header.ImmediateDestination = "231380104"
	file.Header.ImmediateOrigin = "121042882"
	file.Header.FileCreationDate = "190816"
	file.Header.ImmediateDestinationName = "Federal Reserve Bank"
	file.Header.ImmediateOriginName = "My Bank Name"
	file.AddBatch(batch)
	if err := file.Create(); err != nil {
		t.Fatalf("test setup: %v", err)
	}

	var buf bytes.Buffer
	if err := NewWriter(&buf).Write(file); err != nil {
		t.Fatalf("test setup: %v", err)
	}

	// The regular Reader finds two entries with three addenda each.
	read, err := NewReader(bytes.NewReader(buf.Bytes())).Read()
	if err != nil {
		t.Fatalf("test setup: %v", err)
	}
	if n := len(read.Batches[0].GetEntries()); n != 2 {
		t.Fatalf("test setup: reader found %d entries", n)
	}

	iter := NewIterator(bytes.NewReader(buf.Bytes()))
	var traces []string
	var total int
	for {
		_, entry, err := iter.NextEntry()
		if err != nil {
			t.Fatalf("NextEntry: %v", err)
		}
		if entry == nil {
			break
		}
		traces = append(traces, entry.TraceNumber)
		total += entry.Amount
		if len(entry.Addenda05) != 3 {
			t.Errorf("entry %s returned with %d addenda, want 3", entry.TraceNumber, len(entry.Addenda05))
		}
		if len(traces) > 10 {
			t.Fatal("iterator returned far too many entries")
		}
	}
	if len(traces) != 2 {
		t.Errorf("iterator returned %d entries %v, want 2", len(traces), traces)
	}
	if total != 300 {
		t.Errorf("sum of iterated entry amounts = %d, want 300", total)
	}
}
