package ach

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

// Finding 01: Iterator.NextEntry returns immediately after parsing only the first
// addenda record on an entry, losing remaining addenda on the first yield and
// yielding the same entry repeatedly as a duplicate payment on subsequent calls.
func TestFinding01_IteratorNextEntryMultipleAddenda(t *testing.T) {
	bh := mockBatchCTXHeader()
	bh.ServiceClassCode = DebitsOnly
	bh.BatchNumber = 1

	e1 := NewEntryDetail()
	e1.TransactionCode = CheckingDebit
	e1.SetRDFI("231380104")
	e1.DFIAccountNumber = "123456789"
	e1.Amount = 10000
	e1.IdentificationNumber = "ID001"
	e1.SetCATXAddendaRecords(2)
	e1.SetCATXReceivingCompany("Acme Corp")
	e1.AddendaRecordIndicator = 1
	e1.SetTraceNumber(bh.ODFIIdentification, 1)

	a1 := NewAddenda05()
	a1.PaymentRelatedInformation = "INVOICE 1001"
	a1.SequenceNumber = 1
	a1.EntryDetailSequenceNumber = 1
	a2 := NewAddenda05()
	a2.PaymentRelatedInformation = "INVOICE 1002"
	a2.SequenceNumber = 2
	a2.EntryDetailSequenceNumber = 1
	e1.AddAddenda05(a1)
	e1.AddAddenda05(a2)

	e2 := NewEntryDetail()
	e2.TransactionCode = CheckingDebit
	e2.SetRDFI("231380104")
	e2.DFIAccountNumber = "987654321"
	e2.Amount = 25000
	e2.IdentificationNumber = "ID002"
	e2.SetCATXAddendaRecords(0)
	e2.SetCATXReceivingCompany("Beta LLC")
	e2.AddendaRecordIndicator = 0
	e2.SetTraceNumber(bh.ODFIIdentification, 2)

	batch := NewBatchCTX(bh)
	batch.AddEntry(e1)
	batch.AddEntry(e2)
	require.NoError(t, batch.Create())

	file := NewFile()
	file.SetHeader(mockFileHeader())
	file.AddBatch(batch)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))

	iter := NewIterator(bytes.NewReader(buf.Bytes()))
	var entries []*EntryDetail
	for {
		_, ed, err := iter.NextEntry()
		require.NoError(t, err)
		if ed == nil {
			break
		}
		entries = append(entries, ed)
	}

	require.Len(t, entries, 2, "iterator must yield each entry exactly once")
	require.Equal(t, e1.TraceNumber, entries[0].TraceNumber)
	require.Len(t, entries[0].Addenda05, 2, "first entry must include all its Addenda05 records")
	require.Equal(t, "INVOICE 1001", entries[0].Addenda05[0].PaymentRelatedInformation)
	require.Equal(t, "INVOICE 1002", entries[0].Addenda05[1].PaymentRelatedInformation)
	require.Equal(t, e2.TraceNumber, entries[1].TraceNumber)
	require.Equal(t, 25000, entries[1].Amount)
}
