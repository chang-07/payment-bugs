package ach

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinding07_IteratorMultipleAddendaPerEntry(t *testing.T) {
	bh := NewBatchHeader()
	bh.ServiceClassCode = CreditsOnly
	bh.CompanyName = "Acme Corp"
	bh.CompanyIdentification = "123456789"
	bh.StandardEntryClassCode = CTX
	bh.CompanyEntryDescription = "INVOICE"
	bh.EffectiveEntryDate = "250115"
	bh.ODFIIdentification = "12104288"

	ed := NewEntryDetail()
	ed.TransactionCode = CheckingCredit
	ed.SetRDFI("231380104")
	ed.DFIAccountNumber = "123456789"
	ed.Amount = 25000
	ed.IdentificationNumber = "INV001"
	ed.SetCATXAddendaRecords(3)
	ed.SetCATXReceivingCompany("Receiver Inc")
	ed.AddendaRecordIndicator = 1
	ed.SetTraceNumber(bh.ODFIIdentification, 1)

	for i := 1; i <= 3; i++ {
		a05 := NewAddenda05()
		a05.PaymentRelatedInformation = "EDI SEGMENT"
		a05.SequenceNumber = i
		a05.EntryDetailSequenceNumber = 1
		ed.AddAddenda05(a05)
	}

	batch := NewBatchCTX(bh)
	batch.AddEntry(ed)
	require.NoError(t, batch.Create())

	file := NewFile()
	fh := NewFileHeader()
	fh.ImmediateDestination = "231380104"
	fh.ImmediateOrigin = "121042882"
	fh.FileCreationDate = "250114"
	fh.FileCreationTime = "1200"
	fh.ImmediateDestinationName = "Dest Bank"
	fh.ImmediateOriginName = "Origin Bank"
	file.SetHeader(fh)
	file.AddBatch(batch)
	require.NoError(t, file.Create())

	var buf bytes.Buffer
	require.NoError(t, NewWriter(&buf).Write(file))

	iter := NewIterator(bytes.NewReader(buf.Bytes()))
	var entries []*EntryDetail
	for {
		_, entry, err := iter.NextEntry()
		require.NoError(t, err)
		if entry == nil {
			break
		}
		entries = append(entries, entry)
	}

	// The file has exactly 1 entry with 3 Addenda05 records; NextEntry must yield
	// it once with all 3 addenda attached, not duplicate the entry 3 times.
	require.Len(t, entries, 1)
	require.Len(t, entries[0].Addenda05, 3)
}
